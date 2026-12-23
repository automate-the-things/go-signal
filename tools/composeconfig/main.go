// Command composeconfig prints one value of the configuration that `docker compose config --format json` writes, read from standard input, for `make integration-test`.
//
// It is a Go program, not a jq filter, because every machine that runs the Makefile has Go. The configuration can hold credentials, so no message quotes it.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

const usage = "usage: composeconfig project-name | secret-file <secret>"

// projectName is the form Compose requires of a project name.
var projectName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

type composeConfig struct {
	Name    string `json:"name"`
	Secrets map[string]struct {
		File string `json:"file"`
	} `json:"secrets"`
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "composeconfig:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	var value func(composeConfig) (string, error)
	switch {
	case len(args) == 1 && args[0] == "project-name":
		value = project
	case len(args) == 2 && args[0] == "secret-file":
		value = func(c composeConfig) (string, error) { return secretFile(c, args[1]) }
	default:
		return errors.New(usage)
	}

	raw, err := io.ReadAll(stdin)
	if err != nil {
		return fmt.Errorf("read the configuration: %w", err)
	}
	var config composeConfig
	if json.Unmarshal(raw, &config) != nil {
		return errors.New("the configuration is not the JSON `docker compose config --format json` writes")
	}
	v, err := value(config)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, v)
	return err
}

func project(c composeConfig) (string, error) {
	if !projectName.MatchString(c.Name) {
		return "", errors.New("the configuration has no valid project name")
	}
	return c.Name, nil
}

// secretFile returns the path of the named secret's file, or an error when the shell and bake would not both take the path as it is.
func secretFile(c composeConfig, name string) (string, error) {
	escaped := c.Secrets[name].File
	if escaped == "" {
		return "", fmt.Errorf("the configuration has no file for the %s secret", name)
	}
	// Compose writes each dollar sign twice. A single one was not escaped, and bake would interpolate it.
	if strings.Contains(strings.ReplaceAll(escaped, "$$", ""), "$") {
		return "", fmt.Errorf("the path of the %s secret has a dollar sign Compose did not escape", name)
	}
	path := strings.ReplaceAll(escaped, "$$", "$")
	// Bake reads the entitlement fs.read=* as every file.
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("the path of the %s secret is not absolute", name)
	}
	// The shell drops a trailing newline, bake's YAML parser reads U+0085 as a space, and U+FFFD stands for bytes that are not UTF-8.
	for _, r := range path {
		if unicode.IsControl(r) || r == unicode.ReplacementChar {
			return "", fmt.Errorf("the path of the %s secret has the character %U, which cannot be passed to bake; rename the file or its directory", name, r)
		}
	}
	return path, nil
}
