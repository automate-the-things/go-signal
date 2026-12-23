package build

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// stubDocker stands in for docker. It logs every call, its arguments each ended by a unit separator, and refuses one that is not the call of the same number in the file want. `compose config` prints the file config, which stands for the configuration Compose resolves; bake stores what it reads. The call whose number is in the file fail exits with 7.
const stubDocker = `#!/bin/sh
dir=$(dirname "$0")
{ printf '%s\037' "$@"; echo; } >> "$dir/calls"
n=$(($(wc -l < "$dir/calls")))
if [ "$(tail -n 1 "$dir/calls")" != "$(sed -n "${n}p" "$dir/want")" ]; then
	echo "stub docker: call $n is not expected" >&2
	exit 64
fi
if [ "$1" = compose ] && [ "$COMPOSE_COMPATIBILITY" != false ]; then
	echo "stub docker: Compose would not look up <project>-<service>" >&2
	exit 65
fi
[ "$n" != "$(cat "$dir/fail")" ] || exit 7
case "$n" in
1) cat "$dir/config" ;;
2) cat > "$dir/baked" ;;
esac
`

// configCall and runCall are the arguments of the two docker compose calls of `make integration-test`.
var (
	configCall = []string{"compose", "-f", ".devcontainer/docker-compose.yml", "config", "--format", "json"}
	runCall    = []string{"compose", "-f", ".devcontainer/docker-compose.yml", "run", "--rm", "integration"}
)

// bakeCall returns the arguments of the docker buildx call for a project and the path of its gomodauth secret.
func bakeCall(project, secret string) []string {
	return []string{
		"buildx", "bake", "-f", "-", "--load",
		"--allow=fs.read=" + secret,
		"--set", "signal-server.tags=" + project + "-signal-server",
		"--set", "signal-cli.tags=" + project + "-signal-cli",
		"--set", "integration.tags=" + project + "-integration",
		"signal-server", "signal-cli", "integration",
	}
}

// resolvedConfig is a configuration as `docker compose config --format json` writes it, with every dollar sign doubled.
func resolvedConfig(t *testing.T, project string, secrets map[string]any) string {
	t.Helper()

	raw, err := json.Marshal(map[string]any{
		"name":      project,
		"services":  map[string]any{"integration": map[string]any{"environment": map[string]string{"name": "decoy", "TOKEN": "sentinel-credential"}}},
		"secrets":   secrets,
		"x-secrets": map[string]any{"gomodauth": map[string]string{"file": "/decoy"}},
	})
	if err != nil {
		t.Fatalf("encode the configuration: %v", err)
	}
	return strings.ReplaceAll(string(raw), "$", "$$") + "\n"
}

// secretAt is the secrets section with the gomodauth secret at path.
func secretAt(path string) map[string]any {
	return map[string]any{"another": map[string]string{"file": "/decoy"}, "gomodauth": map[string]string{"name": "p_gomodauth", "file": path}}
}

// makeIntegrationTest runs `make integration-test` with dir as the build directory, pathEnv as PATH and args added to the command line. Of the variables the target or Compose reads, the environment has only those in env.
func makeIntegrationTest(dir, pathEnv string, args []string, env ...string) (string, error) {
	// -o test-tls: the certificates are not under test.
	args = append([]string{"--no-print-directory", "-o", "test-tls", "integration-test", "BUILD_DIR=" + dir}, args...)
	cmd := exec.Command("make", args...) //nolint:gosec // dir is a test's own TempDir, and args are literals of the tests.
	cmd.Dir = repoRoot
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		// SIGNAL_SERVER_URL selects the in-container branch of the target, and an outer make hands its own flags down.
		if slices.Contains([]string{"PATH", "SIGNAL_SERVER_URL", "GOMODAUTH_ENV", "MAKEFLAGS", "MFLAGS", "GNUMAKEFLAGS", "MAKEOVERRIDES", "MAKELEVEL"}, name) ||
			strings.HasPrefix(name, "COMPOSE_") || strings.HasPrefix(name, "BUILDX_BAKE") {
			continue
		}
		cmd.Env = append(cmd.Env, kv)
	}
	cmd.Env = append(cmd.Env, "PATH="+pathEnv)
	cmd.Env = append(cmd.Env, env...)

	out, err := cmd.CombinedOutput()
	return string(out), err
}

// writeFiles writes each file to dir; the one named docker is executable.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()

	for name, content := range files {
		mode := os.FileMode(0o600)
		if name == "docker" {
			mode = 0o700
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), mode); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
}

// readFile returns the content of a file in dir, empty when there is none.
func readFile(t *testing.T, dir, name string) string {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // dir is a test's own TempDir.
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(raw)
}

// splitArgs undoes the encoding of a call's arguments.
func splitArgs(line string) []string {
	return strings.Split(strings.TrimSuffix(line, "\x1f"), "\x1f")
}

// integrationRun is what one `make integration-test` against the stub docker did.
type integrationRun struct {
	calls  [][]string // the arguments of each docker call
	baked  string     // the configuration bake read
	output string
	err    error
}

// runIntegrationTarget runs `make integration-test` with args against the stub docker, which prints config, expects the calls want and fails the call numbered fail, if any.
func runIntegrationTarget(t *testing.T, config string, want [][]string, fail int, args []string, env ...string) integrationRun {
	t.Helper()

	var expected strings.Builder
	for _, call := range want {
		expected.WriteString(strings.Join(call, "\x1f") + "\x1f\n")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"docker": stubDocker, "config": config, "want": expected.String(), "fail": strconv.Itoa(fail)})

	out, err := makeIntegrationTest(dir, dir+string(os.PathListSeparator)+os.Getenv("PATH"), args, env...)
	run := integrationRun{baked: readFile(t, dir, "baked"), output: out, err: err}
	for line := range strings.Lines(readFile(t, dir, "calls")) {
		run.calls = append(run.calls, splitArgs(strings.TrimSuffix(line, "\n")))
	}
	if !slices.EqualFunc(run.calls, want, slices.Equal) {
		t.Errorf("docker is called with\n%q\nwant\n%q", run.calls, want)
	}
	if strings.Contains(out, "sentinel-credential") {
		t.Errorf("the target printed the resolved configuration:\n%s", out)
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
	writeFiles(t, dir, map[string]string{"gomodauth.env": ""})
	return filepath.Join(dir, "gomodauth.env")
}

// TestIntegrationBuildsWhatComposeResolves asserts the exact docker calls: bake tags the images of the project Compose resolves, may read the one file Compose resolves as the gomodauth secret, and builds from the configuration Compose printed. The values in make's own environment are decoys.
func TestIntegrationBuildsWhatComposeResolves(t *testing.T) {
	t.Parallel()

	decoy := writeCredentials(t, "decoy")
	for _, tc := range []struct{ name, project, secret string }{
		{"plain", "from-compose", writeCredentials(t, "creds")},
		{"a numeric project name", "123", writeCredentials(t, "creds")},
		{"no credentials", "p", "/dev/null"},
		{"a double quote", "p", writeCredentials(t, `my "creds"`)},
		{"a single quote", "p", writeCredentials(t, "it's")},
		{"a backslash", "p", writeCredentials(t, `a\b\\n\"`)},
		{"a space", "p", writeCredentials(t, " my  creds ")},
		{"a dollar sign", "p", writeCredentials(t, "$HOME $$ ${x} $(id)")},
		{"characters of YAML, CSV and the shell", "p", writeCredentials(t, "a: b #1, {*} `id` &;|<>")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			config := resolvedConfig(t, tc.project, secretAt(tc.secret))
			run := runIntegrationTarget(t, config, [][]string{configCall, bakeCall(tc.project, tc.secret), runCall}, 0, nil,
				"COMPOSE_PROJECT_NAME=decoy", "GOMODAUTH_ENV="+decoy, "COMPOSE_COMPATIBILITY=true")
			if run.err != nil {
				t.Fatalf("make integration-test: %v\n%s", run.err, run.output)
			}
			if run.baked != config {
				t.Errorf("bake read\n%s\nwant the configuration Compose resolved:\n%s", run.baked, config)
			}
		})
	}
}

// TestIntegrationIgnoresCompatibilityMode asserts that no way of setting COMPOSE_COMPATIBILITY reaches Compose: stubDocker refuses a compose call that has it on.
func TestIntegrationIgnoresCompatibilityMode(t *testing.T) {
	t.Parallel()

	const on = "COMPOSE_COMPATIBILITY=true"
	for _, tc := range []struct {
		name      string
		args, env []string
	}{
		{"in the environment", nil, []string{on}},
		{"in the environment, which make -e prefers", []string{"-e"}, []string{on}},
		{"on the command line", []string{on}, nil},
		{"on the command line of an outer make", nil, []string{"MAKEFLAGS= -- " + on, "MAKELEVEL=1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			run := runIntegrationTarget(t, resolvedConfig(t, "p", secretAt("/dev/null")), [][]string{configCall, bakeCall("p", "/dev/null"), runCall}, 0, tc.args, tc.env...)
			if run.err != nil {
				t.Errorf("make integration-test: %v\n%s", run.err, run.output)
			}
		})
	}
}

// TestIntegrationStopsAtAFailedCall asserts that a docker call that fails fails the target, and that nothing runs after it.
func TestIntegrationStopsAtAFailedCall(t *testing.T) {
	t.Parallel()

	calls := [][]string{configCall, bakeCall("p", "/dev/null"), runCall}
	for i, name := range []string{"config", "bake", "run"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			run := runIntegrationTarget(t, resolvedConfig(t, "p", secretAt("/dev/null")), calls[:i+1], i+1, nil)
			if run.err == nil {
				t.Errorf("make integration-test passed:\n%s", run.output)
			}
		})
	}
}

// TestIntegrationRejectsAConfiguration asserts nothing is built or run, and the message names the cause, when the configuration lacks a value the build needs or has one bake cannot be given.
func TestIntegrationRejectsAConfiguration(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, config, want string }{
		{"not JSON", "name: p\n", "cannot read the project name"},
		{"no project name", resolvedConfig(t, "", secretAt("/dev/null")), "cannot read the project name"},
		{"no secret", resolvedConfig(t, "p", nil), "no file for the gomodauth secret"},
		{"a secret without a path", resolvedConfig(t, "p", map[string]any{"gomodauth": map[string]bool{"external": true}}), "no file for the gomodauth secret"},
		{"no such file", resolvedConfig(t, "p", secretAt(filepath.Join(t.TempDir(), "missing"))), "the gomodauth secret is not a readable file"},
		{"a directory", resolvedConfig(t, "p", secretAt(t.TempDir())), "the gomodauth secret is not a readable file"},
		{"a path bake reads as every file", resolvedConfig(t, "p", secretAt("*")), "the gomodauth secret is not absolute"},
		{"a path bake reads as another", resolvedConfig(t, "p", secretAt(writeCredentials(t, "a\u0085b"))), "U+0085"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			run := runIntegrationTarget(t, tc.config, [][]string{configCall}, 0, nil)
			if run.err == nil {
				t.Errorf("make integration-test passed:\n%s", run.output)
			}
			if !strings.Contains(run.output, tc.want) {
				t.Errorf("the message does not have %q:\n%s", tc.want, run.output)
			}
		})
	}
}

// TestIntegrationWorkflowRunsOnParserChanges asserts a push that changes only the configuration parser runs the integration workflow.
func TestIntegrationWorkflowRunsOnParserChanges(t *testing.T) {
	t.Parallel()

	var workflow struct {
		On struct {
			Push struct{ Paths []string }
		} `yaml:"on"`
	}
	if err := yaml.Unmarshal([]byte(readFile(t, filepath.Join(repoRoot, ".github", "workflows"), "integration.yml")), &workflow); err != nil {
		t.Fatalf("decode the workflow: %v", err)
	}
	if paths := workflow.On.Push.Paths; !slices.Contains(paths, "tools/composeconfig/**") {
		t.Errorf("the push paths %q do not have the parser", paths)
	}
}

// TestIntegrationNeedsGo asserts the target names the missing parser, and calls no docker, when go is not on PATH.
func TestIntegrationNeedsGo(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	// Only shell builtins: stubDocker's tools are not on this PATH, so it could not log a call.
	writeFiles(t, dir, map[string]string{"docker": "#!/bin/sh\necho \"$@\" >> \"${0%/*}/calls\"\n"})
	mkdir, err := exec.LookPath("mkdir")
	if err != nil {
		t.Fatalf("find mkdir: %v", err)
	}
	if err := os.Symlink(mkdir, filepath.Join(dir, "mkdir")); err != nil {
		t.Fatalf("link mkdir: %v", err)
	}

	out, err := makeIntegrationTest(dir, dir, nil)
	if err == nil {
		t.Errorf("make integration-test passed:\n%s", out)
	}
	if !strings.Contains(out, "integration-test: go is not on PATH") {
		t.Errorf("the message does not name go:\n%s", out)
	}
	if calls := readFile(t, dir, "calls"); calls != "" {
		t.Errorf("docker was called: %q", calls)
	}
}
