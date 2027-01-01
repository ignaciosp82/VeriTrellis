package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

const portabilityProjectID = "6f1c2a4e-8b3d-4c7a-9e21-5d0f3b8a7c64"

func TestEvidencePortability(t *testing.T) {
	if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
		t.Skip("modified copies of a signed test binary do not run on Apple silicon")
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// Two runner copies with different bytes stand for different machines.
	runner := "vtrunner"
	if runtime.GOOS == "windows" {
		runner += ".exe"
	}
	binaries := map[string]string{}
	for _, machine := range []string{"ci", "laptop"} {
		dir := t.TempDir()
		data, err := os.ReadFile(executable)
		if err != nil {
			t.Fatal(err)
		}
		if machine == "laptop" {
			data = append(data, []byte("laptop build")...)
		}
		if err := os.WriteFile(filepath.Join(dir, runner), data, 0o700); err != nil {
			t.Fatal(err)
		}
		binaries[machine] = dir
	}
	originalPath := os.Getenv("PATH")
	useMachine := func(machine string) {
		t.Setenv("PATH", binaries[machine]+string(os.PathListSeparator)+originalPath)
	}

	keys := t.TempDir()
	vtIn := func(root string, args ...string) (string, error) {
		t.Helper()
		var output bytes.Buffer
		err := run(context.Background(), args, func() (string, error) { return root, nil }, &output)
		return output.String(), err
	}
	okIn := func(root string, args ...string) string {
		t.Helper()
		output, err := vtIn(root, args...)
		if err != nil {
			t.Fatalf("vt %v: %v\n%s", args, err, output)
		}
		return output
	}
	keygen := func(name string) (private, public string) {
		t.Helper()
		output := okIn(keys, "evidence", "keygen", "--output", name)
		_, public, _ = strings.Cut(output, "signer = ")
		data, err := os.ReadFile(filepath.Join(keys, name))
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(data)), strings.Trim(strings.TrimSpace(public), `"`)
	}
	private, public := keygen("ci.key")
	untrusted, _ := keygen("other.key")
	if _, err := vtIn(keys, "evidence", "keygen", "--output", "ci.key"); err == nil {
		t.Fatal("keygen overwrote an existing key")
	}

	git := func(root string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
		return strings.TrimSpace(string(output))
	}
	write := func(root, name, content string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	criterionState := func(root, id string) string {
		t.Helper()
		var status project.Status
		if err := json.Unmarshal([]byte(okIn(root, "status", "--format", "json")), &status); err != nil {
			t.Fatal(err)
		}
		for _, criterion := range status.Requirements[0].Criteria {
			if criterion.ID == id {
				return criterion.State
			}
		}
		t.Fatalf("missing criterion %s", id)
		return ""
	}

	// workspace creates the exporting repository, records evidence with the given outcome
	// (pass or fail) on the CI machine and returns the repository, its commit and a signed bundle.
	workspace := func(match, projectID, outcome string) (string, string, string) {
		t.Helper()
		root := t.TempDir()
		// The ignored behavior.txt decides the outcome without changing the commit or the plan.
		write(root, ".gitignore", "behavior.txt\n")
		write(root, "behavior.txt", outcome)
		write(root, "openspec/specs/example/spec.md", "## Requirements\n\n### Requirement: REQ-001 Example\n\n#### Scenario: SC-001 Check\n\n#### Scenario: SC-002 Review\n")
		write(root, "mapping.yaml", "requirements:\n  - id: REQ-001\n    criteria:\n      - id: SC-001\n        tests: [smoke]\n      - id: SC-002\n        manual: true\n")
		id := ""
		if projectID != "" {
			id = fmt.Sprintf("id = %q\n", projectID)
		}
		write(root, "veritrellis.toml", fmt.Sprintf(`[project]
name = "portable"
root = "."
%s
[paths]
mappings = ["mapping.yaml"]

[security]
execution_mode = "local"
allow_network = true

[evidence.trust]
match = %q

[evidence.trust.keys]
ci = %q

[profiles.smoke]
selector = "smoke"
command = [%q, "-test.run=^TestVerificationSubprocess$", "--", "from-file"]
timeout_seconds = 10
`, id, match, public, strings.TrimSuffix(runner, ".exe")))
		git(root, "init", "--quiet")
		git(root, "config", "core.autocrlf", "false")
		git(root, "add", ".")
		git(root, "-c", "user.name=VeriTrellis", "-c", "user.email=vt@example.test", "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture")
		okIn(root, "init")
		okIn(root, "requirements", "import", "--apply")
		useMachine("ci")
		base := []string{"verify", "--requirement", "REQ-001", "--criterion", "SC-001", "--profile", "smoke"}
		plan := okIn(root, append(slices.Clone(base), "--dry-run")...)
		_, approval, _ := strings.Cut(plan, "Approval: ")
		if _, err := vtIn(root, append(base, "--approve", strings.TrimSpace(approval))...); (err == nil) != (outcome == "pass") {
			t.Fatalf("verify with outcome %s: %v", outcome, err)
		}
		okIn(root, "evidence", "add-manual", "--requirement", "REQ-001", "--criterion", "SC-002",
			"--author", "Reviewer", "--result", "passed", "--description", "Checked by hand")
		if want := map[string]string{"pass": "VERIFIED", "fail": "FAILED"}[outcome]; criterionState(root, "SC-001") != want {
			t.Fatalf("local evidence is not current as %s", want)
		}
		bundle := filepath.Join(t.TempDir(), "run.zip")
		if projectID != "" {
			t.Setenv(project.DefaultSigningKey, private)
			output := okIn(root, "evidence", "export", "--revision", "HEAD", "--output", bundle)
			if !strings.Contains(output, "Automated evidence: 1") || !strings.Contains(output, "Manual reviews: 1") {
				t.Fatalf("unexpected export:\n%s", output)
			}
			if _, err := vtIn(root, "evidence", "export", "--output", bundle); err == nil || !strings.Contains(err.Error(), "already exists") {
				t.Fatalf("export overwrote a bundle: %v", err)
			}
		}
		return root, git(root, "rev-parse", "HEAD"), bundle
	}
	clone := func(origin string) string {
		t.Helper()
		root := filepath.Join(t.TempDir(), "clone")
		git(filepath.Dir(root), "-c", "core.autocrlf=false", "clone", "--quiet", origin, root)
		write(root, "behavior.txt", "pass")
		okIn(root, "init")
		okIn(root, "requirements", "import", "--apply")
		return root
	}

	t.Run("cross-kind UID", func(t *testing.T) {
		origin, _, bundle := workspace("strict", portabilityProjectID, "pass")
		for _, tables := range [][2]string{{"manual_evidence", "verification_evidence"}, {"verification_evidence", "manual_evidence"}} {
			target := clone(origin)
			okIn(target, "evidence", "import", bundle)
			db, err := sql.Open("sqlite", filepath.Join(target, ".veritrellis", "state.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			// Leave just the opposite kind, with the incoming UID.
			if _, err := db.Exec("UPDATE " + tables[0] + " SET evidence_uid=(SELECT evidence_uid FROM " + tables[1] + "); DELETE FROM " + tables[1]); err != nil {
				t.Fatal(err)
			}
			before := okIn(target, "history", "--format", "json", "REQ-001")
			for _, args := range [][]string{{"evidence", "import", "--dry-run", bundle}, {"evidence", "import", bundle}} {
				if _, err := vtIn(target, args...); err == nil || !strings.Contains(err.Error(), "conflicts") {
					t.Errorf("expected UID conflict with %s, got %v", tables[0], err)
				}
				if okIn(target, "history", "--format", "json", "REQ-001") != before {
					t.Fatal("partial import after UID conflict")
				}
			}
		}
	})

	t.Run("credential isolation", func(t *testing.T) {
		root, _, _ := workspace("strict", portabilityProjectID, "pass")
		const name = "VT_TEST_PROTECTED_KEY"
		const sentinel = "SENTINEL_TEST_CREDENTIAL"
		t.Setenv(sentinel, "")
		check := func(label string, data string) {
			t.Helper()
			for _, secret := range []string{private, strings.TrimPrefix(private, "vt-ed25519-key:"), sentinel} {
				if strings.Contains(data, secret) {
					t.Errorf("credential exposed in %s", label)
				}
			}
		}
		for _, tc := range []struct {
			ref, value string
			success    bool
		}{
			{"", "", false},
			{private, "", false},
			{sentinel, "", false},
			{name, sentinel, false},
			{name, private, true},
		} {
			if tc.ref != "" {
				t.Setenv(project.DefaultSigningKey, sentinel)
			}
			t.Setenv(name, tc.value)
			path := filepath.Join(t.TempDir(), "export.zip")
			out, err := vtIn(root, "evidence", "export", "--output", path, "--key-env", tc.ref)
			check("output", out)
			if err != nil {
				check("error", err.Error())
			}
			if (err == nil) != tc.success {
				t.Fatal("unexpected signing result")
			}
			if tc.success {
				for _, entry := range readZip(t, path) {
					check("entry", entry.name+string(entry.data))
				}
			} else if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("failed export left a file")
			}
			check("history", okIn(root, "history", "--format", "json", "REQ-001"))
			files, err := filepath.Glob(filepath.Join(root, ".veritrellis", "state.db*"))
			if err != nil || len(files) == 0 {
				t.Fatal("missing database")
			}
			for _, file := range files {
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				check("storage", string(data))
			}
		}
	})

	t.Run("duplicate export", func(t *testing.T) {
		root, _, _ := workspace("strict", portabilityProjectID, "pass")
		db, err := sql.Open("sqlite", filepath.Join(root, ".veritrellis", "state.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if _, err := db.Exec("UPDATE manual_evidence SET evidence_uid=(SELECT evidence_uid FROM verification_evidence)"); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "bad.zip")
		if _, err := vtIn(root, "evidence", "export", "--output", path); err == nil || !strings.Contains(err.Error(), "repeated evidence identifier") {
			t.Fatalf("duplicate export: %v", err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("unexpected output: %v", err)
		}
	})

	t.Run("conflicting replay", func(t *testing.T) {
		origin, _, bundle := workspace("strict", portabilityProjectID, "pass")
		target := clone(origin)
		db, err := sql.Open("sqlite", filepath.Join(target, ".veritrellis", "state.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		for _, change := range []string{
			"verification_evidence SET evidence_uid=CAST(evidence_uid AS BLOB)",
			"verification_evidence SET duration_ms=duration_ms+1",
			"verification_evidence SET exit_code=99",
			"verification_evidence SET recorded_at='2001-01-01T00:00:00.000Z'",
			"verification_evidence SET evidence_type='changed'",
			"verification_evidence SET evidence_origin='changed'",
			"verification_evidence SET context_portable='changed'",
			"verification_evidence SET context_strict='changed'",
			"manual_evidence SET evidence_uid=CAST(evidence_uid AS BLOB)",
			"manual_evidence SET author='different reviewer'",
			"manual_evidence SET description='different description'",
			"manual_evidence SET recorded_at='2001-01-01T00:00:00.000Z'",
		} {
			okIn(target, "evidence", "import", bundle)
			if _, err := db.Exec("UPDATE " + change); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"evidence", "import", "--dry-run", bundle}, {"evidence", "import", bundle}} {
				if _, err := vtIn(target, args...); err == nil || !strings.Contains(err.Error(), "conflicts") {
					t.Errorf("%s: expected conflict, got %v", change, err)
				}
			}
			var n int
			if err := db.QueryRow("SELECT (SELECT count(*) FROM manual_evidence)+count(*) FROM verification_evidence").Scan(&n); err != nil || n != 2 {
				t.Errorf("%s: count %d, err=%v", change, n, err)
			}
			if _, err := db.Exec("DELETE FROM verification_evidence; DELETE FROM manual_evidence"); err != nil {
				t.Fatal(err)
			}
		}
	})

	t.Run("committed policy", func(t *testing.T) {
		origin, _, bundle := workspace("strict", portabilityProjectID, "pass")
		target := clone(origin)
		raw, err := os.ReadFile(filepath.Join(target, project.ConfigFile))
		if err != nil {
			t.Fatal(err)
		}
		for _, change := range [][2]string{{"ci = ", "local = "}, {"match = \"strict\"", "match = \"portable\""}, {portabilityProjectID, "different-project"}} {
			write(target, project.ConfigFile, strings.Replace(string(raw), change[0], change[1], 1))
			for _, args := range [][]string{{"evidence", "import", "--dry-run", bundle}, {"evidence", "import", bundle}} {
				if _, err := vtIn(target, args...); err == nil || !strings.Contains(err.Error(), "committed") {
					t.Errorf("accepted policy override %q: %v", change[0], err)
				}
			}
		}
		write(target, project.ConfigFile, "# unrelated edit\n"+string(raw))
		if output := okIn(target, "evidence", "import", bundle); !strings.Contains(output, "Imported automated evidence: 1") {
			t.Fatal(output)
		}
	})

	t.Run("strict", func(t *testing.T) {
		origin, revision, bundle := workspace("strict", portabilityProjectID, "pass")
		target := clone(origin)
		preview := okIn(target, "evidence", "import", "--dry-run", bundle)
		if !strings.Contains(preview, "Would import automated evidence: 1") || !strings.Contains(preview, "Commit: "+revision) {
			t.Fatalf("unexpected preview:\n%s", preview)
		}
		if strings.Contains(okIn(target, "history", "REQ-001"), "imported from") {
			t.Fatal("dry run recorded evidence")
		}
		db, err := sql.Open("sqlite", filepath.Join(target, ".veritrellis", "state.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		for _, table := range []string{"verification_evidence", "manual_evidence"} {
			if _, err := db.Exec("CREATE TRIGGER skip_import BEFORE INSERT ON " + table + " BEGIN SELECT RAISE(IGNORE); END"); err != nil {
				t.Fatal(err)
			}
			if _, err := vtIn(target, "evidence", "import", bundle); err == nil || !strings.Contains(err.Error(), "incomplete history write") {
				t.Fatalf("skipped %s: %v", table, err)
			}
			var n int
			if err := db.QueryRow("SELECT (SELECT count(*) FROM verification_evidence)+(SELECT count(*) FROM manual_evidence)").Scan(&n); err != nil || n != 0 {
				t.Fatalf("partial import: %d rows, %v", n, err)
			}
			if _, err := db.Exec("DROP TRIGGER skip_import"); err != nil {
				t.Fatal(err)
			}
		}
		output := okIn(target, "evidence", "import", bundle)
		if !strings.Contains(output, "Imported automated evidence: 1") || !strings.Contains(output, "Imported manual reviews: 1") || !strings.Contains(output, "Signer: ci") {
			t.Fatalf("unexpected import:\n%s", output)
		}
		again := okIn(target, "evidence", "import", bundle)
		if !strings.Contains(again, "Imported automated evidence: 0") || !strings.Contains(again, "Already present: 2") {
			t.Fatalf("reimport duplicated evidence:\n%s", again)
		}
		history := okIn(target, "history", "REQ-001")
		if strings.Count(history, "imported from ci@") != 2 {
			t.Fatalf("history does not mark imported evidence:\n%s", history)
		}
		// Another executable keeps strict evidence historical; the same one makes it current.
		useMachine("laptop")
		if state := criterionState(target, "SC-001"); state != "PENDING" {
			t.Fatalf("strict evidence from another executable is %s", state)
		}
		if state := criterionState(target, "SC-002"); state != "VERIFIED" {
			t.Fatalf("imported manual review is %s", state)
		}
		useMachine("ci")
		if state := criterionState(target, "SC-001"); state != "VERIFIED" {
			t.Fatalf("strict evidence from the same executable is %s", state)
		}
		if !strings.Contains(okIn(target, "status"), "imported from ci@") {
			t.Fatal("status does not mark imported evidence")
		}
		// Bundles round-trip back into the exporting workspace without duplicates.
		if back := okIn(origin, "evidence", "import", bundle); !strings.Contains(back, "Already present: 2") {
			t.Fatalf("round trip duplicated evidence:\n%s", back)
		}

		rejected := func(path, reason string) {
			t.Helper()
			if _, err := vtIn(target, "evidence", "import", path); err == nil || !strings.Contains(err.Error(), reason) {
				t.Fatalf("expected %q, got %v", reason, err)
			}
		}
		files := readZip(t, bundle)
		untrustedSigner := slices.Clone(files)
		const marker = "SENTINEL_UNTRUSTED_SIGNER"
		for i, entry := range untrustedSigner {
			if entry.name == "manifest.sig" {
				untrustedSigner[i].data = []byte(`{"algorithm":"ed25519","public_key":"` + marker + `","signature":""}`)
			}
		}
		badPath := writeZip(t, untrustedSigner)
		for _, args := range [][]string{{"evidence", "import", badPath}, {"evidence", "import", "--dry-run", badPath}} {
			out, err := vtIn(target, args...)
			if err == nil || strings.Contains(out+err.Error(), marker) {
				t.Error("untrusted signer accepted or echoed")
			}
		}
		for _, field := range []string{"schema", marker} {
			path := writeZip(t, resign(t, files, private, func(m map[string]any) { m[field] = marker }))
			out, err := vtIn(target, "evidence", "import", "--dry-run", path)
			if err == nil || strings.Contains(out+err.Error(), marker) {
				t.Error("accepted or echoed private manifest metadata")
			}
		}
		altered := slices.Clone(files)
		for i := range altered {
			if altered[i].name == "evidence.json" {
				altered[i].data = bytes.Replace(altered[i].data, []byte(`"PASSED"`), []byte(`"FAILED"`), 1)
			}
		}
		rejected(writeZip(t, altered), "does not match the signed digest")
		rejected(writeZip(t, append(slices.Clone(files), zipEntry{"../escape.txt", []byte("x")})), "unexpected bundle entry")
		rejected(writeZip(t, resign(t, files, private, func(m map[string]any) {
			m["project"].(map[string]any)["id"] = "another-project"
		})), "belongs to another project")
		rejected(writeZip(t, resign(t, files, private, func(m map[string]any) {
			m["revision"] = strings.Repeat("a", 40)
		})), "not present in this repository")
		rejected(writeZip(t, resign(t, files, untrusted, func(map[string]any) {})), "is not listed under evidence.trust.keys")
	})

	t.Run("portable", func(t *testing.T) {
		origin, _, bundle := workspace("portable", portabilityProjectID, "pass")
		target := clone(origin)
		useMachine("laptop")
		okIn(target, "evidence", "import", bundle)
		if state := criterionState(target, "SC-001"); state != "VERIFIED" {
			t.Fatalf("portable evidence from another executable is %s", state)
		}
	})

	t.Run("latest", func(t *testing.T) {
		// CI recorded a failure; the clone passes later. Importing the older bundle afterwards
		// must not override the newer local outcome, and status and trend must agree.
		origin, _, bundle := workspace("strict", portabilityProjectID, "fail")
		target := clone(origin)
		useMachine("ci")
		base := []string{"verify", "--requirement", "REQ-001", "--criterion", "SC-001", "--profile", "smoke"}
		plan := okIn(target, append(slices.Clone(base), "--dry-run")...)
		_, approval, _ := strings.Cut(plan, "Approval: ")
		okIn(target, append(base, "--approve", strings.TrimSpace(approval))...)
		if output := okIn(target, "evidence", "import", bundle); !strings.Contains(output, "Imported automated evidence: 1") {
			t.Fatalf("unexpected import:\n%s", output)
		}
		if state := criterionState(target, "SC-001"); state != "VERIFIED" {
			t.Fatalf("an older imported failure overrides the newer local pass: %s", state)
		}
		var trend project.VerificationTrend
		if err := json.Unmarshal([]byte(okIn(target, "history", "--trend", "--format", "json")), &trend); err != nil {
			t.Fatal(err)
		}
		last := trend.Revisions[len(trend.Revisions)-1]
		if len(last.Requirements) != 1 || last.Requirements[0].State != "VERIFIED" {
			t.Fatalf("trend disagrees with status: %+v", last.Requirements)
		}
		// The manifest fingerprints the configuration committed at the exported revision.
		original, err := os.ReadFile(filepath.Join(origin, "veritrellis.toml"))
		if err != nil {
			t.Fatal(err)
		}
		committed := sha256.Sum256(original)
		write(origin, "veritrellis.toml", "# uncommitted edit\n"+string(original))
		edited := filepath.Join(t.TempDir(), "edited.zip")
		okIn(origin, "evidence", "export", "--output", edited)
		for _, entry := range readZip(t, edited) {
			if entry.name != "manifest.json" {
				continue
			}
			var manifest struct{ Configuration map[string]string }
			if err := json.Unmarshal(entry.data, &manifest); err != nil {
				t.Fatal(err)
			}
			if manifest.Configuration["veritrellis.toml"] != hex.EncodeToString(committed[:]) {
				t.Fatalf("manifest fingerprints the working tree: %v", manifest.Configuration)
			}
		}

		// Bundle timestamps must use the fixed millisecond format that vt records.
		files := readZip(t, bundle)
		var digest [32]byte
		var size int
		for i := range files {
			if files[i].name == "evidence.json" {
				var records map[string]any
				if err := json.Unmarshal(files[i].data, &records); err != nil {
					t.Fatal(err)
				}
				records["automated"].([]any)[0].(map[string]any)["recorded_at"] = "2026-01-02T03:04:05Z"
				data, err := json.Marshal(records)
				if err != nil {
					t.Fatal(err)
				}
				files[i].data, digest, size = data, sha256.Sum256(data), len(data)
			}
		}
		resigned := writeZip(t, resign(t, files, private, func(m map[string]any) {
			entry := m["files"].([]any)[0].(map[string]any)
			entry["sha256"], entry["size"] = hex.EncodeToString(digest[:]), size
		}))
		if _, err := vtIn(target, "evidence", "import", resigned); err == nil || !strings.Contains(err.Error(), "invalid timestamp") {
			t.Fatalf("expected an invalid timestamp rejection, got %v", err)
		}
	})

	t.Run("identity", func(t *testing.T) {
		origin, _, _ := workspace("strict", "", "pass")
		t.Setenv(project.DefaultSigningKey, private)
		_, err := vtIn(origin, "evidence", "export", "--output", filepath.Join(t.TempDir(), "run.zip"))
		if err == nil || !strings.Contains(err.Error(), "add id =") {
			t.Fatalf("export without project.id: %v", err)
		}
	})
}

type zipEntry struct {
	name string
	data []byte
}

func readZip(t *testing.T, path string) []zipEntry {
	t.Helper()
	reader, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var entries []zipEntry
	for _, file := range reader.File {
		handle, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(handle)
		handle.Close()
		if err != nil {
			t.Fatal(err)
		}
		entries = append(entries, zipEntry{file.Name, data})
	}
	return entries
}

func writeZip(t *testing.T, entries []zipEntry) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bundle.zip")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	for _, entry := range entries {
		w, err := writer.Create(entry.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(entry.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

// resign edits the manifest and signs it again, so that only the checked field differs.
func resign(t *testing.T, entries []zipEntry, private string, edit func(map[string]any)) []zipEntry {
	t.Helper()
	seed, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(private, "vt-ed25519-key:"))
	if err != nil {
		t.Fatal(err)
	}
	key := ed25519.NewKeyFromSeed(seed)
	result := slices.Clone(entries)
	var manifest []byte
	for i := range result {
		if result[i].name == "manifest.json" {
			var value map[string]any
			if err := json.Unmarshal(result[i].data, &value); err != nil {
				t.Fatal(err)
			}
			edit(value)
			if manifest, err = json.Marshal(value); err != nil {
				t.Fatal(err)
			}
			result[i].data = manifest
		}
	}
	for i := range result {
		if result[i].name == "manifest.sig" {
			signature, err := json.Marshal(map[string]string{
				"algorithm":  "ed25519",
				"public_key": "ed25519:" + base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)),
				"signature":  base64.StdEncoding.EncodeToString(ed25519.Sign(key, manifest)),
			})
			if err != nil {
				t.Fatal(err)
			}
			result[i].data = signature
		}
	}
	return result
}
