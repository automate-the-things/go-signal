package main

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

// secretConfig is a configuration whose gomodauth secret has the given file, as Compose writes it.
func secretConfig(t *testing.T, file string) string {
	t.Helper()

	raw, err := json.Marshal(map[string]any{
		"name":    "p",
		"secrets": map[string]any{"another": map[string]string{"file": "/decoy"}, "gomodauth": map[string]string{"file": file}},
	})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return string(raw)
}

func TestRunPrintsTheValue(t *testing.T) {
	t.Parallel()

	secret := []string{"secret-file", "gomodauth"}
	for _, tc := range []struct {
		name, config string
		args         []string
		want         string
	}{
		{"project name", `{"name":"my_app-1","services":{"name":{}}}`, []string{"project-name"}, "my_app-1"},
		{"plain path", secretConfig(t, "/a/b.env"), secret, "/a/b.env"},
		{"double quote", secretConfig(t, `/a "b"/c`), secret, `/a "b"/c`},
		{"backslash", secretConfig(t, `/a\n\\b`), secret, `/a\n\\b`},
		{"space, comma, hash and star", secretConfig(t, "/a b, #c/* "), secret, "/a b, #c/* "},
		{"escaped dollar signs", secretConfig(t, "/$$HOME/$$$$x/$${y}"), secret, "/$HOME/$$x/${y}"},
		{"not ASCII", secretConfig(t, "/é/😀&<>"), secret, "/é/😀&<>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder
			if err := run(tc.args, strings.NewReader(tc.config), &out); err != nil {
				t.Fatalf("run: %v", err)
			}
			if out.String() != tc.want+"\n" {
				t.Errorf("printed %q, want %q", out.String(), tc.want+"\n")
			}
		})
	}
}

func TestRunRejects(t *testing.T) {
	t.Parallel()

	project, secret := []string{"project-name"}, []string{"secret-file", "gomodauth"}
	for _, tc := range []struct {
		name, config string
		args         []string
		want         string
	}{
		{"no command", "{}", nil, "usage"},
		{"an unknown command", "{}", []string{"image"}, "usage"},
		{"no secret named", "{}", []string{"secret-file"}, "usage"},
		{"YAML", "name: sentinel-credential", project, "not the JSON"},
		{"a value of another type", `{"name":{"x":"sentinel-credential"}}`, project, "not the JSON"},
		{"no name", `{"x-name":"p"}`, project, "no valid project name"},
		{"a name Compose refuses", `{"name":"a b"}`, project, "no valid project name"},
		{"no secrets", `{"name":"p"}`, secret, "no file for the gomodauth secret"},
		{"a secret without a file", `{"secrets":{"gomodauth":{"external":true}}}`, secret, "no file for the gomodauth secret"},
		{"a lone dollar sign", secretConfig(t, "/a/$HOME"), secret, "dollar sign"},
		{"an odd run of dollar signs", secretConfig(t, "/a/$$$x"), secret, "dollar sign"},
		{"every file", secretConfig(t, "*"), secret, "not absolute"},
		{"a newline", secretConfig(t, "/a\n"), secret, "U+000A"},
		{"a next-line character", secretConfig(t, "/a\u0085b"), secret, "U+0085"},
		{"bytes that are not UTF-8", secretConfig(t, "/a\xffb"), secret, "U+FFFD"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder
			err := run(tc.args, strings.NewReader(tc.config), &out)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error is %v, want one with %q", err, tc.want)
			}
			if strings.Contains(err.Error(), "sentinel-credential") {
				t.Errorf("the message quotes the configuration: %v", err)
			}
			if out.Len() != 0 {
				t.Errorf("printed %q before failing", out.String())
			}
		})
	}
}

func TestRunReportsAReadFailure(t *testing.T) {
	t.Parallel()

	broken := errors.New("broken pipe")
	if err := run([]string{"project-name"}, iotest.ErrReader(broken), &strings.Builder{}); !errors.Is(err, broken) {
		t.Errorf("error is %v, want %v", err, broken)
	}
}
