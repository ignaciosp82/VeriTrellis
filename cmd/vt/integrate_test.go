package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

func TestIntegrateAgentSkill(t *testing.T) {
	root := t.TempDir()
	vt := func(args ...string) (string, error) {
		t.Helper()
		var output bytes.Buffer
		err := run(context.Background(), append([]string{"integrate"}, args...), func() (string, error) { return root, nil }, &output)
		return output.String(), err
	}
	ok := func(want string, args ...string) {
		t.Helper()
		output, err := vt(args...)
		if err != nil || !strings.Contains(output, want) {
			t.Fatalf("vt integrate %v: %v\n%s", args, err, output)
		}
	}
	fails := func(want string, args ...string) {
		t.Helper()
		output, err := vt(args...)
		if err == nil || !strings.Contains(output+err.Error(), want) {
			t.Fatalf("vt integrate %v succeeded or lacks %q: %v\n%s", args, want, err, output)
		}
	}
	bundled, err := project.AgentSkillFiles()
	if err != nil || len(bundled["SKILL.md"]) == 0 || len(bundled) < 2 {
		t.Fatalf("bundled skill: %v %d", err, len(bundled))
	}
	read := func(name string) string {
		t.Helper()
		return readFile(t, filepath.Join(root, filepath.FromSlash(name)))
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	shared := ".agents/skills/veritrellis/"

	// Without --agent the skill goes to the shared Agent Skills directory.
	fails("Skill missing: "+shared+"SKILL.md", "--check")
	ok("Skill available at: " + shared + "SKILL.md")
	for name, content := range bundled {
		if read(shared+name) != string(content) {
			t.Fatalf("%s differs from the bundled file", name)
		}
	}
	ok("Skill current: "+shared+"SKILL.md", "--check")

	// Every agent installs to its directory and agents sharing one write it once.
	for _, agent := range project.AgentNames() {
		ok("Skill available at: ", "--agent", agent)
	}
	output, err := vt("--agent", "codex", "--agent", "copilot", "--agent", "claude-code", "--agent", "thinkrail", "--agent", "kiro")
	if err != nil || strings.Count(output, "Skill available at:") != 3 {
		t.Fatalf("shared directories were not deduplicated: %v\n%s", err, output)
	}
	for _, dir := range []string{".claude", ".agents", ".kiro", ".continue", ".trae"} {
		if read(dir+"/skills/veritrellis/SKILL.md") != string(bundled["SKILL.md"]) {
			t.Fatalf("%s did not receive the skill", dir)
		}
	}
	fails(`unknown agent "aider"`, "--agent", "aider")
	fails("cannot be combined", "--force", "--check")

	// A copy installed by v0.4.0, before manifests existed, is updated in place.
	claude := ".claude/skills/veritrellis/"
	if err := os.RemoveAll(filepath.Join(root, ".claude")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, claude), 0o700); err != nil {
		t.Fatal(err)
	}
	legacy := readFile(t, filepath.Join("testdata", "legacy-skill-v0.4.0.md"))
	write(claude+"SKILL.md", legacy)
	fails("Skill outdated: "+claude+"SKILL.md", "--agent", "claude-code", "--check")
	if read(claude+"SKILL.md") != legacy {
		t.Fatal("--check wrote the skill")
	}
	ok("Skill updated at: "+claude+"SKILL.md", "--agent", "claude-code")
	if read(claude+"SKILL.md") != string(bundled["SKILL.md"]) || read(claude+"references/runners.md") != string(bundled["references/runners.md"]) {
		t.Fatal("legacy skill was not updated")
	}

	// Without a manifest, any other SKILL.md is a local edit.
	if err := os.Remove(filepath.Join(root, claude, ".veritrellis-skill.json")); err != nil {
		t.Fatal(err)
	}
	write(claude+"SKILL.md", legacy+"Local note\n")
	fails("local edits in "+claude[:len(claude)-1], "--agent", "claude-code")
	if !strings.HasSuffix(read(claude+"SKILL.md"), "Local note\n") {
		t.Fatal("installation replaced an edited skill")
	}

	// A file that matches the installed manifest is outdated and replaced.
	manifest := read(shared + ".veritrellis-skill.json")
	write(shared+"references/setup.md", "older bundled text\n")
	write(shared+".veritrellis-skill.json", regexp.MustCompile(`("references/setup.md": ")[0-9a-f]+`).ReplaceAllString(manifest, "${1}"+hash("older bundled text\n")))
	fails("Skill outdated: "+shared+"SKILL.md", "--check")
	ok("Skill updated at: " + shared + "SKILL.md")
	if read(shared+"references/setup.md") != string(bundled["references/setup.md"]) || read(shared+".veritrellis-skill.json") != manifest {
		t.Fatal("outdated skill was not updated")
	}

	// Line endings converted by Git do not count as edits. The bundle itself
	// has CRLF endings when built from a Windows checkout.
	lf := strings.ReplaceAll(string(bundled["SKILL.md"]), "\r\n", "\n")
	write(shared+"SKILL.md", strings.ReplaceAll(lf, "\n", "\r\n"))
	ok("Skill current: ", "--check")

	// Local edits block every write until --force replaces them.
	write(shared+"SKILL.md", "local edit")
	fails("Skill edited locally: "+shared+"SKILL.md (SKILL.md)", "--agent", "agents", "--agent", "kiro")
	if read(shared+"SKILL.md") != "local edit" {
		t.Fatal("installation did not preserve the edited skill")
	}
	ok("Skill replaced local edits at: "+shared+"SKILL.md (SKILL.md)", "--force")
	ok("Skill current: ", "--check")
	ok("Skill replaced local edits at: .claude/skills/veritrellis/SKILL.md", "--agent", "claude-code", "--force")

	// Files dropped from the bundle are removed only when unedited.
	write(shared+"references/old.md", "retired\n")
	write(shared+".veritrellis-skill.json", strings.Replace(manifest, "\"files\": {", "\"files\": {\n    \"references/old.md\": \""+hash("retired\n")+"\",", 1))
	ok("Skill updated at: ", "--agent", "agents")
	if _, err := os.Stat(filepath.Join(root, shared, "references/old.md")); !os.IsNotExist(err) {
		t.Fatalf("retired file was kept: %v", err)
	}

	// The manifest is project content: names outside the skill are refused.
	write("outside.txt", "keep\n")
	write(shared+".veritrellis-skill.json", strings.Replace(manifest, "\"files\": {", "\"files\": {\n    \"../../../outside.txt\": \""+hash("keep\n")+"\",", 1))
	fails("invalid file name", "--agent", "agents")
	fails("invalid file name", "--check")
	if read("outside.txt") != "keep\n" {
		t.Fatal("a manifest entry removed a file outside the skill")
	}
	write(shared+".veritrellis-skill.json", "not json")
	fails("rerun with --force", "--agent", "agents")
	ok("Skill available at: "+shared+"SKILL.md", "--agent", "agents", "--force")
	if read("outside.txt") != "keep\n" || read(shared+".veritrellis-skill.json") != manifest {
		t.Fatal("--force did not rewrite the manifest")
	}

	// Links inside the skill path are refused.
	elsewhere := t.TempDir()
	if err := os.RemoveAll(filepath.Join(root, ".trae/skills/veritrellis")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(root, ".trae/skills/veritrellis")); err != nil {
		t.Logf("symbolic links unavailable: %v", err)
		return
	}
	fails("unexpected file type", "--agent", "trae")
	fails("unexpected file type", "--agent", "trae", "--force")
	if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
		t.Fatalf("installation wrote through a link: %v", entries)
	}
}

// hash matches the line-ending independent hash stored in skill manifests.
func hash(content string) string {
	sum := sha256.Sum256([]byte(strings.ReplaceAll(content, "\r\n", "\n")))
	return hex.EncodeToString(sum[:])
}
