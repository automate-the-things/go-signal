package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// stubDocker stands in for docker: `compose ... config` prints the project name and the gomodauth secret as Compose resolves them, from the environment first and then from the .env file beside the stub, or fails when there is no such file. STUB_SECRET=none or =nofile in that file drops the secret or its path. Every call's arguments are logged, each ended by a unit separator, and so are the configuration printed and the one bake reads.
const stubDocker = `#!/bin/sh
dir=$(dirname "$0")
{ [ $# -eq 0 ] || printf '%s\037' "$@"; echo; } >> "$dir/calls"
case "$*" in
"compose "*" config")
	[ -f "$dir/.env" ] || { echo "no configuration" >&2; exit 14; }
	if [ -n "${GOMODAUTH_ENV+set}" ]; then
		path=$GOMODAUTH_ENV
		. "$dir/.env"
	else
		. "$dir/.env"
		path=$GOMODAUTH_ENV
	fi
	path=$(printf '%s' "${path:-/dev/null}" | sed 's/[$]/$$/g')
	case "$path" in *"#"*) path="'$(printf '%s' "$path" | sed "s/'/''/g")'" ;; esac
	{
		printf 'name: %s\nservices:\n  integration:\n    environment:\n      name: decoy\n      TOKEN: sentinel-credential\n' "$COMPOSE_PROJECT_NAME"
		printf 'secrets:\n  another:\n    file: /decoy/before\n'
		case "$STUB_SECRET" in
		none) ;;
		nofile) printf '  gomodauth:\n    external: true\n' ;;
		*) printf '  gomodauth:\n    name: x_gomodauth\n    file: %s\n' "$path" ;;
		esac
		printf '  gomodauth2:\n    file: /decoy/after\nx-gomodauth:\n  gomodauth:\n    file: /decoy/extension\n'
	} | tee "$dir/config"
	;;
"buildx bake "*)
	cat > "$dir/baked"
	;;
esac
`

// integrationRun is what one `make integration-test` against the stub docker did.
type integrationRun struct {
	calls         [][]string // the arguments of each docker call
	config, baked string     // the configuration Compose resolved, and the one bake read
	output        string
	err           error
}

// grants returns the entitlements given to bake, the second docker call.
func (r integrationRun) grants() []string {
	var grants []string
	for _, a := range r.calls[1] {
		if strings.HasPrefix(a, "--allow") {
			grants = append(grants, a)
		}
	}
	return grants
}

// runIntegrationTarget runs `make integration-test` against the stub docker, with env added to the environment.
func runIntegrationTarget(t *testing.T, dotenv string, env ...string) integrationRun {
	t.Helper()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(stubDocker), 0o700); err != nil { //nolint:gosec // an executable test fixture must be executable.
		t.Fatalf("write stub: %v", err)
	}
	if dotenv != "" {
		if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(dotenv), 0o600); err != nil {
			t.Fatalf("write .env: %v", err)
		}
	}

	// -o test-tls: the certificates are not under test. SIGNAL_SERVER_URL selects the in-container branch of the target, and the values Compose resolves must come from the .env file or env alone.
	cmd := exec.Command("make", "--no-print-directory", "-o", "test-tls", "integration-test", "BUILD_DIR="+dir)
	cmd.Dir = repoRoot
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !slices.Contains([]string{"PATH", "SIGNAL_SERVER_URL", "COMPOSE_PROJECT_NAME", "GOMODAUTH_ENV", "STUB_SECRET"}, name) {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	cmd.Env = append(cmd.Env, env...)

	out, err := cmd.CombinedOutput()
	run := integrationRun{output: string(out), err: err}
	read := func(name string) string {
		raw, readErr := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // path is this test's own TempDir.
		if readErr != nil && !os.IsNotExist(readErr) {
			t.Fatalf("read %s: %v", name, readErr)
		}
		return string(raw)
	}
	log := read("calls")
	if log == "" {
		t.Fatalf("the target never invoked docker: %v\n%s", err, out)
	}
	for line := range strings.Lines(log) {
		run.calls = append(run.calls, strings.Split(strings.TrimSuffix(line, "\x1f\n"), "\x1f"))
	}
	run.config, run.baked = read("config"), read("baked")
	if strings.Contains(run.output, "sentinel-credential") {
		t.Errorf("the target printed the resolved configuration:\n%s", run.output)
	}
	return run
}

// writeCredentials creates a credential file in a new directory of the given name and returns its path.
func writeCredentials(t *testing.T, dirName string) string {
	t.Helper()

	dir := filepath.Join(t.TempDir(), dirName)
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("create the credential directory: %v", err)
	}
	path := filepath.Join(dir, "gomodauth.env")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("write the credential file: %v", err)
	}
	return path
}

// TestIntegrationImagesFollowTheComposeProject asserts the built tags are the ones `compose run` looks up when only Compose knows the project name.
func TestIntegrationImagesFollowTheComposeProject(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, dotenv, project string }{
		{"plain", "COMPOSE_PROJECT_NAME=from-dotenv", "from-dotenv"},
		{"quoted by YAML", `COMPOSE_PROJECT_NAME='"123"'`, "123"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			creds := writeCredentials(t, "creds")
			run := runIntegrationTarget(t, tc.dotenv, "GOMODAUTH_ENV="+creds)
			if run.err != nil {
				t.Fatalf("make integration-test: %v\n%s", run.err, run.output)
			}
			if len(run.calls) != 3 {
				t.Fatalf("want config, bake and run, got %q", run.calls)
			}
			for _, svc := range []string{"signal-server", "signal-cli", "integration"} {
				if want := svc + ".tags=" + tc.project + "-" + svc; !slices.Contains(run.calls[1], want) {
					t.Errorf("bake does not set %s: %q", want, run.calls[1])
				}
			}
			if want := []string{"--allow=fs.read=" + creds}; !slices.Equal(run.grants(), want) {
				t.Errorf("bake grants %q, want %q", run.grants(), want)
			}
			if !strings.HasSuffix(strings.Join(run.calls[2], " "), "run --rm integration") {
				t.Errorf("last call is %q, want compose run", run.calls[2])
			}
		})
	}
}

// TestIntegrationGrantsTheSecretComposeResolves asserts bake may read the one file Compose resolves as the gomodauth secret, wherever its path is set, and builds from the configuration Compose resolved.
func TestIntegrationGrantsTheSecretComposeResolves(t *testing.T) {
	t.Parallel()

	plain, other := writeCredentials(t, "creds"), writeCredentials(t, "other")
	spaced, quoted := writeCredentials(t, "my creds"), writeCredentials(t, "it's $HOME #1")
	const project = "COMPOSE_PROJECT_NAME=p\n"
	for _, tc := range []struct {
		name, dotenv string
		env          []string
		want         string
	}{
		{"only in .env", project + "GOMODAUTH_ENV=" + plain, nil, plain},
		{"in the environment", project, []string{"GOMODAUTH_ENV=" + plain}, plain},
		{"the environment wins", project + "GOMODAUTH_ENV=" + other, []string{"GOMODAUTH_ENV=" + plain}, plain},
		{"unset", project, nil, "/dev/null"},
		{"a space, in .env", project + "GOMODAUTH_ENV='" + spaced + "'", nil, spaced},
		{"a space, in the environment", project, []string{"GOMODAUTH_ENV=" + spaced}, spaced},
		{"quoted by YAML", project, []string{"GOMODAUTH_ENV=" + quoted}, quoted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			run := runIntegrationTarget(t, tc.dotenv, tc.env...)
			if run.err != nil {
				t.Fatalf("make integration-test: %v\n%s", run.err, run.output)
			}
			if len(run.calls) != 3 {
				t.Fatalf("want config, bake and run, got %q", run.calls)
			}
			if want := []string{"--allow=fs.read=" + tc.want}; !slices.Equal(run.grants(), want) {
				t.Errorf("bake grants %q, want %q", run.grants(), want)
			}
			if i := slices.Index(run.calls[1], "-f"); i < 0 || run.calls[1][i+1] != "-" || run.config == "" || run.baked != run.config {
				t.Errorf("bake %q read\n%s\nwant the configuration Compose resolved:\n%s", run.calls[1], run.baked, run.config)
			}
			// `compose run` resolves the same file the same way as `compose config`.
			if resolve, start := run.calls[0], run.calls[2]; !slices.Equal(resolve[:len(resolve)-1], start[:len(resolve)-1]) {
				t.Errorf("compose is called with %q, then %q", resolve, start)
			}
		})
	}
}

// TestIntegrationFailsWithoutAComposeProject asserts nothing is built or run when Compose cannot resolve the configuration, or resolves no project name.
func TestIntegrationFailsWithoutAComposeProject(t *testing.T) {
	t.Parallel()

	for name, dotenv := range map[string]string{"config fails": "", "no name": "COMPOSE_PROJECT_NAME="} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			run := runIntegrationTarget(t, dotenv)
			if run.err == nil {
				t.Errorf("make integration-test passed:\n%s", run.output)
			}
			if len(run.calls) != 1 {
				t.Errorf("docker was called after the failure: %q", run.calls)
			}
		})
	}
}

// TestIntegrationFailsWithoutTheSecretFile asserts nothing is built or run, and the message names the secret, when Compose resolves no path for it or one that is not a readable file.
func TestIntegrationFailsWithoutTheSecretFile(t *testing.T) {
	t.Parallel()

	const project = "COMPOSE_PROJECT_NAME=p\n"
	for name, dotenv := range map[string]string{
		"no secret":      project + "STUB_SECRET=none",
		"no path":        project + "STUB_SECRET=nofile",
		"no such file":   project + "GOMODAUTH_ENV=" + filepath.Join(t.TempDir(), "missing"),
		"is a directory": project + "GOMODAUTH_ENV=" + t.TempDir(),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			run := runIntegrationTarget(t, dotenv)
			if run.err == nil {
				t.Errorf("make integration-test passed:\n%s", run.output)
			}
			if !strings.Contains(run.output, "the gomodauth secret") {
				t.Errorf("the message does not name the secret:\n%s", run.output)
			}
			if len(run.calls) != 1 {
				t.Errorf("docker was called after the failure: %q", run.calls)
			}
		})
	}
}
