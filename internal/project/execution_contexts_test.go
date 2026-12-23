package project

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSharedExecutionContexts(t *testing.T) {
	root := t.TempDir()
	tool := filepath.Join(t.TempDir(), "tool.exe")
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write(tool, "first")
	write(filepath.Join(root, ConfigFile), `
[security]
execution_mode = "local"
allow_network = true

[profiles.one]
selector = "one"
command = ['`+tool+`', "one"]
timeout_seconds = 10

[profiles.two]
selector = "two"
command = ['`+tool+`', "two"]
timeout_seconds = 10
`)
	resolve := func(cfg configuration, name string) resolvedProfile {
		t.Helper()
		profile, err := resolveProfile(context.Background(), cfg, name)
		if err != nil {
			t.Fatal(err)
		}
		return profile
	}
	load := func() configuration {
		t.Helper()
		_, cfg, err := verificationConfiguration(root)
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	cfg := load()
	one := resolve(cfg, "one")
	write(tool, "second")
	two := resolve(cfg, "two")
	if one.binaryHash != two.binaryHash || one.command[1] != "one" || two.command[1] != "two" {
		t.Fatalf("one plan must read a shared executable once: %+v %+v", one, two)
	}
	if later := resolve(load(), "one"); later.binaryHash == one.binaryHash {
		t.Fatal("the next plan must notice the changed executable")
	}
}

func TestSharedDockerContext(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Docker CLI is a shell script")
	}
	root, dir := t.TempDir(), t.TempDir()
	image := "sha256:" + strings.Repeat("a", 64)
	calls := filepath.Join(dir, "calls")
	script := `#!/bin/sh
echo call >> '` + calls + `'
case "$*" in
*inspect*) echo '{"ID":"` + image + `","OS":"linux"}' ;;
*) echo '{"OSType":"linux","ID":"engine","ServerVersion":"1","MemoryLimit":true,"CPUCfsQuota":true,"PidsLimit":true}' ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	config := "[security]\nexecution_mode = \"docker\"\n"
	for _, name := range []string{"one", "two"} {
		config += "\n[profiles." + name + "]\nselector = \"" + name + "\"\ncommand = [\"tool\"]\ntimeout_seconds = 10\nimage = \"" + image + "\"\n"
	}
	config += "\n[profiles.report]\nselector = \"suite::case\"\ncommand = [\"tool\", \"{report_dir}\"]\ntimeout_seconds = 10\nresult_format = \"junit-xml\"\nimage = \"" + image + "\"\n"
	if err := os.WriteFile(filepath.Join(root, ConfigFile), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	_, cfg, err := verificationConfiguration(root)
	if err != nil {
		t.Fatal(err)
	}
	flags := make(map[string]string)
	for _, name := range []string{"one", "report", "two"} {
		profile, err := resolveProfile(context.Background(), cfg, name)
		if err != nil {
			t.Fatal(err)
		}
		flags[name] = profile.docker.Bootstrap + strings.Join(profile.docker.Flags, " ")
	}
	if flags["one"] != flags["two"] || flags["one"] == flags["report"] {
		t.Fatal("the settings of a report profile must not reach other profiles")
	}
	data, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	if count := strings.Count(string(data), "call"); count != 2 {
		t.Fatalf("one plan must query the engine and the image once, got %d calls", count)
	}
}
