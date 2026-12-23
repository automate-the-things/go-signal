package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// stubDocker stands in for docker: `compose ... config` prints the project name found only in the .env file beside the stub, or fails when there is no such file; every call's arguments are logged.
const stubDocker = `#!/bin/sh
dir=$(dirname "$0")
echo "$*" >> "$dir/calls"
case "$*" in
"compose "*" config")
	[ -f "$dir/.env" ] || { echo "no configuration" >&2; exit 14; }
	. "$dir/.env"
	printf 'name: %s\nservices:\n  integration:\n    environment:\n      name: decoy\n' "$COMPOSE_PROJECT_NAME"
	;;
esac
`

// runIntegrationTarget runs `make integration-test` against the stub docker and returns the docker calls it made.
func runIntegrationTarget(t *testing.T, dotenv string) (calls []string, output string, err error) {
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

	// -o test-tls: the certificates are not under test. SIGNAL_SERVER_URL selects the in-container branch of the target, and COMPOSE_PROJECT_NAME must come from the .env file alone.
	cmd := exec.Command("make", "--no-print-directory", "-o", "test-tls", "integration-test", "BUILD_DIR="+dir)
	cmd.Dir = repoRoot
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !slices.Contains([]string{"PATH", "SIGNAL_SERVER_URL", "COMPOSE_PROJECT_NAME", "GOMODAUTH_ENV"}, name) {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"), "GOMODAUTH_ENV=/run/creds/gomodauth.env")

	out, err := cmd.CombinedOutput()
	raw, readErr := os.ReadFile(filepath.Join(dir, "calls")) //nolint:gosec // path is this test's own TempDir.
	if readErr != nil {
		t.Fatalf("the target never invoked docker: %v\n%s", readErr, out)
	}
	return strings.Split(strings.TrimSpace(string(raw)), "\n"), string(out), err
}

// TestIntegrationImagesFollowTheComposeProject asserts the built tags are the ones `compose run` looks up when only Compose knows the project name.
func TestIntegrationImagesFollowTheComposeProject(t *testing.T) {
	for _, tc := range []struct{ name, dotenv, project string }{
		{"plain", "COMPOSE_PROJECT_NAME=from-dotenv", "from-dotenv"},
		{"quoted by YAML", `COMPOSE_PROJECT_NAME='"123"'`, "123"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls, out, err := runIntegrationTarget(t, tc.dotenv)
			if err != nil {
				t.Fatalf("make integration-test: %v\n%s", err, out)
			}
			if len(calls) != 3 {
				t.Fatalf("want config, bake and run, got %q", calls)
			}
			bake := strings.Fields(calls[1])
			for _, svc := range []string{"signal-server", "signal-cli", "integration"} {
				if want := svc + ".tags=" + tc.project + "-" + svc; !slices.Contains(bake, want) {
					t.Errorf("bake does not set %s: %q", want, calls[1])
				}
			}
			var grants []string
			for _, a := range bake {
				if strings.HasPrefix(a, "--allow") {
					grants = append(grants, a)
				}
			}
			if want := []string{"--allow=fs.read=/run/creds/gomodauth.env"}; !slices.Equal(grants, want) {
				t.Errorf("bake grants %q, want %q", grants, want)
			}
			if !strings.HasSuffix(calls[2], "run --rm integration") {
				t.Errorf("last call is %q, want compose run", calls[2])
			}
		})
	}
}

// TestIntegrationFailsWithoutAComposeProject asserts nothing is built or run when Compose cannot resolve the configuration, or resolves no project name.
func TestIntegrationFailsWithoutAComposeProject(t *testing.T) {
	for name, dotenv := range map[string]string{"config fails": "", "no name": "COMPOSE_PROJECT_NAME="} {
		t.Run(name, func(t *testing.T) {
			calls, out, err := runIntegrationTarget(t, dotenv)
			if err == nil {
				t.Errorf("make integration-test passed:\n%s", out)
			}
			if len(calls) != 1 {
				t.Errorf("docker was called after the failure: %q", calls)
			}
		})
	}
}
