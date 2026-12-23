package build

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// smokeRequired is the variable that makes a missing docker plugin fail the smoke test instead of skipping it. CI sets it.
const smokeRequired = "INTEGRATION_SMOKE_REQUIRED"

// planDocker runs the real docker for the calls of `make integration-test` that need no daemon: Compose resolves the real file, and bake prints its plan instead of building it. In place of `compose run` it asks Compose, in the same environment, which images that would look up.
const planDocker = `#!/bin/sh
dir=$(dirname "$0")
case "$*" in
"compose -f .devcontainer/docker-compose.yml config --format json")
	exec "$REAL_DOCKER" "$@"
	;;
"buildx bake -f - "*)
	printf '%s\037' "$@" > "$dir/bake"
	exec "$REAL_DOCKER" "$@" --print > "$dir/plan"
	;;
"compose -f .devcontainer/docker-compose.yml run --rm integration")
	exec "$REAL_DOCKER" compose -f .devcontainer/docker-compose.yml config --images > "$dir/images"
	;;
esac
echo "unexpected docker call" >&2
exit 64
`

type (
	bakeSecret struct{ ID, Src, Env string }
	bakeOutput struct{ Type, Dest string }
	// bakeTarget is a target of the plan `docker buildx bake --print` writes.
	bakeTarget struct {
		Context, Dockerfile, Target string
		Contexts, Args              map[string]string
		Tags                        []string
		Secret                      []bakeSecret
		Output                      []bakeOutput
	}
)

// realDocker returns the path of a docker with the compose and buildx plugins. Without one it skips the test, or fails it when smokeRequired is set.
func realDocker(t *testing.T) string {
	t.Helper()

	missing := t.Skipf
	if os.Getenv(smokeRequired) != "" {
		missing = t.Fatalf
	}
	docker, err := exec.LookPath("docker")
	if err != nil {
		missing("the smoke test needs the docker CLI: %v", err)
	}
	if docker, err = filepath.Abs(docker); err != nil {
		t.Fatalf("resolve the path of docker: %v", err)
	}
	for _, plugin := range []string{"compose", "buildx"} {
		if out, err := exec.Command(docker, plugin, "version").CombinedOutput(); err != nil { //nolint:gosec // docker is the one on PATH.
			missing("the smoke test needs the docker %s plugin: %v\n%s", plugin, err, out)
		}
	}
	return docker
}

// TestIntegrationBakePlan runs the target's own resolution with the real Compose and bake against the real Compose file, and asserts bake would build the images `compose run` looks up, with the expected contexts, output and secret.
func TestIntegrationBakePlan(t *testing.T) {
	t.Parallel()

	docker := realDocker(t)
	root, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatalf("resolve the repository root: %v", err)
	}
	if root, err = filepath.EvalSymlinks(root); err != nil {
		t.Fatalf("resolve the repository root: %v", err)
	}

	hard := writeCredentials(t, `a "b" \c\\d $HOME $$x ${y}, #e: *`)
	envFile := filepath.Join(t.TempDir(), "compose.env")
	if err := os.WriteFile(envFile, []byte("COMPOSE_PROJECT_NAME=from-file\nCOMPOSE_COMPATIBILITY=true\nGOMODAUTH_ENV='"+hard+"'\n"), 0o600); err != nil {
		t.Fatalf("write the env file: %v", err)
	}
	// Without COMPOSE_DISABLE_ENV_FILE a developer's own .env would decide the values.
	const noEnvFile = "COMPOSE_DISABLE_ENV_FILE=1"
	for _, tc := range []struct {
		name            string
		env             []string
		project, secret string
	}{
		{"nothing set", []string{noEnvFile}, "devcontainer", "/dev/null"},
		{"set in the environment", []string{noEnvFile, "COMPOSE_PROJECT_NAME=from-env", "COMPOSE_COMPATIBILITY=true", "GOMODAUTH_ENV=" + hard}, "from-env", hard},
		{"set in an env file", []string{"COMPOSE_ENV_FILES=" + envFile}, "from-file", hard},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{"docker": planDocker})
			out, err := makeIntegrationTest(dir, dir+string(os.PathListSeparator)+os.Getenv("PATH"), nil, append(tc.env, "REAL_DOCKER="+docker)...)
			if err != nil {
				t.Fatalf("make integration-test: %v\n%s", err, out)
			}

			var plan struct{ Target map[string]bakeTarget }
			if err := json.Unmarshal([]byte(readFile(t, dir, "plan")), &plan); err != nil {
				t.Fatalf("decode the plan of bake: %v", err)
			}
			tls := map[string]string{"tls": filepath.Join(root, "test/tls")}
			secret := []bakeSecret{{ID: "gomodauth", Src: tc.secret}}
			load := []bakeOutput{{Type: "docker"}}
			want := map[string]bakeTarget{
				"signal-server": {Context: root, Dockerfile: "Dockerfile.dev", Tags: []string{tc.project + "-signal-server"}, Secret: secret, Output: load},
				"signal-cli": {
					Context: filepath.Join(root, "test/signal-cli"), Dockerfile: "Dockerfile", Contexts: tls,
					Args: map[string]string{"SIGNAL_SERVER_URL": "https://signal-server:8081"}, Tags: []string{tc.project + "-signal-cli"}, Output: load,
				},
				"integration": {
					Context: root, Dockerfile: ".devcontainer/Dockerfile", Target: "integration", Contexts: tls,
					Tags: []string{tc.project + "-integration"}, Secret: secret, Output: load,
				},
			}
			if !reflect.DeepEqual(plan.Target, want) {
				t.Errorf("bake would build\n%+v\nwant\n%+v", plan.Target, want)
			}

			images := strings.Fields(readFile(t, dir, "images"))
			for service, target := range plan.Target {
				for _, tag := range target.Tags {
					if !slices.Contains(images, tag) {
						t.Errorf("%s is tagged %s, but Compose looks up %q", service, tag, images)
					}
				}
			}
			// --print does not enforce entitlements, so the grant is compared with the secret bake resolved.
			if args := splitArgs(readFile(t, dir, "bake")); !slices.Equal(args, bakeCall(tc.project, tc.secret)) {
				t.Errorf("bake is called with\n%q\nwant\n%q", args, bakeCall(tc.project, tc.secret))
			}
		})
	}
}
