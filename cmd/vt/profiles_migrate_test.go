package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

type migration struct {
	Groups      []project.MigratedGroup
	Kept        []project.KeptProfile
	Diff        string
	MappingDiff string `json:"mapping_diff"`
	Approval    string
	Applied     bool
}

func (p requestProject) migrate(args ...string) migration {
	p.t.Helper()
	var plan migration
	output := p.ok(append([]string{"profiles", "migrate", "--format", "json"}, args...)...)
	if err := json.Unmarshal([]byte(output), &plan); err != nil {
		p.t.Fatalf("%v: %s", err, output)
	}
	return plan
}

func goProfile(name, test, pkg, timeout string, extra ...string) string {
	command := append([]string{"go", "test", "-json", "-count=1"}, extra...)
	command = append(command, "-run", "^"+test+"$", pkg)
	return "[profiles." + name + "]\nselector = \"example.org/shop/cart::" + test + "\"\ncommand = [\"" + strings.Join(command, `", "`) +
		"\"]\nresult_format = \"go-test-json\"\ntimeout_seconds = " + timeout + "\n\n"
}

const cartPackage = "example.org/shop/cart"

// legacyProject repeats Go settings and has profiles that no group can hold.
func legacyProject(t *testing.T) requestProject {
	t.Helper()
	p := newRequestProject(t, "# Added after the outage\n"+goProfile("add", "TestAdd", cartPackage, "60")+
		strings.Replace(goProfile("remove", "TestRemove", cartPackage, "90"), "= 90", "= 90 # slow on CI", 1)+
		goProfile("total", "TestTotal", cartPackage, "60")+
		goProfile("folder", "TestFolder", "./cart", "60")+
		goProfile("tagged", "TestTagged", cartPackage, "60", "-tags=slow")+
		goProfile("long", "TestLong", cartPackage, "900")+
		goProfile("elsewhere", "TestElsewhere", "./other", "60")+
		strings.Replace(goProfile("typed", "TestTyped", cartPackage, "60"), "selector", "evidence_type = \"integration-test\"\nselector", 1)+
		"[profiles.view]\nselector = \"tests/test_view.py::test_view\"\ncommand = [\"python\"]\nresult_format = \"pytest\"\ntimeout_seconds = 30\n")
	p.write("go.mod", "module example.org/shop\n\ngo 1.27\n")
	p.write("cart/cart_test.go", goTestFile("cart", "TestAdd", "TestRemove", "TestTotal", "TestFolder"))
	p.write("other/other_test.go", goTestFile("other", "TestElsewhere"))
	p.write("mapping.yaml", "requirements:\n  - id: ORD-001\n    criteria:\n"+
		"      - id: ORD-001-01\n        tests: [\""+cartPackage+"::TestAdd\", \""+cartPackage+"::TestRemove\"]\n"+
		"      - id: ORD-001-02\n        tests: [\""+cartPackage+"::TestFolder\"]\n")
	p.commit("Legacy profiles")
	return p
}

func TestMigrationPreview(t *testing.T) {
	p := legacyProject(t)
	original := p.read("veritrellis.toml")
	plan := p.migrate()
	if len(plan.Groups) != 1 || plan.Groups[0].Name != "go-tests" || plan.Groups[0].TimeoutSeconds != 60 || plan.MappingDiff != "" || plan.Approval == "" {
		t.Fatalf("plan: %+v", plan)
	}
	var names []string
	for _, check := range plan.Groups[0].Checks {
		names = append(names, check.Name)
		if check.ArgumentsChanged || !slices.Equal(check.Before, check.After) {
			t.Errorf("%s changes its plan: %+v", check.Name, check)
		}
	}
	if !slices.Equal(names, []string{"add", "remove", "total"}) {
		t.Errorf("migrated: %v", names)
	}
	reasons := map[string]string{}
	for _, item := range plan.Kept {
		reasons[item.Name] = item.Reason
	}
	for name, want := range map[string]string{"accept": "exit-code", "refuse": "exit-code", "folder": "--change-arguments", "tagged": "custom arguments",
		"long": "custom arguments", "elsewhere": "not the package", "typed": "evidence_type", "view": "no other profile"} {
		if !strings.Contains(reasons[name], want) {
			t.Errorf("%s: %q lacks %q", name, reasons[name], want)
		}
	}
	if len(reasons) != 8 {
		t.Errorf("kept: %v", reasons)
	}
	for _, part := range []string{"-[profiles.add]", "-timeout_seconds = 90 # slow on CI", "+[reusable_profiles.go-tests.checks]", `+remove = { selector = "example.org/shop/cart::TestRemove", timeout_seconds = 90 }`} {
		if !strings.Contains(plan.Diff, part+"\n") {
			t.Errorf("diff lacks %q:\n%s", part, plan.Diff)
		}
	}
	if strings.Contains(plan.Diff, "-[profiles.folder]") {
		t.Errorf("the diff removes a kept profile:\n%s", plan.Diff)
	}
	text := p.ok("profiles", "migrate", "--change-arguments")
	for _, part := range []string{"Argument: ./cart becomes " + cartPackage, "Mapping files: no change", "Same plan: 3 checks", "Changed arguments: 1 check.", "no base evidence"} {
		if !strings.Contains(text, part) {
			t.Errorf("missing %q:\n%s", part, text)
		}
	}
	if p.read("veritrellis.toml") != original {
		t.Error("the preview edited the configuration")
	}

	kept := p.migrate("--keep", "add, total")
	if len(kept.Groups) != 0 || kept.Approval != "" {
		t.Errorf("a single repeated profile needs no group: %+v", kept)
	}
	if repeated := p.migrate("--keep", "add", "--keep", "total"); len(repeated.Groups) != 0 {
		t.Errorf("a repeated --keep must keep every name: %+v", repeated)
	}
	p.blocked("not a standalone profile", "profiles", "migrate", "--keep", "missing")
}

func TestMigrationApply(t *testing.T) {
	p := legacyProject(t)
	previews := func() map[string]previewCheck {
		var plan struct{ Checks []previewCheck }
		if err := json.Unmarshal([]byte(p.ok("verify", "--all", "--dry-run", "--format", "json")), &plan); err != nil {
			t.Fatal(err)
		}
		result := map[string]previewCheck{}
		for _, check := range plan.Checks {
			result[check.Profile] = check
		}
		return result
	}
	before := previews()
	original := p.read("veritrellis.toml")
	plan := p.migrate("--change-arguments")
	p.write("veritrellis.toml", original+"\n# later\n")
	p.blocked("approval does not match", "profiles", "migrate", "--change-arguments", "--approve", plan.Approval)
	p.write("veritrellis.toml", original)
	p.blocked("approval does not match", "profiles", "migrate", "--approve", plan.Approval)
	if p.read("veritrellis.toml") != original {
		t.Fatal("a rejected approval edited the configuration")
	}
	if !p.migrate("--change-arguments", "--approve", plan.Approval).Applied {
		t.Fatal("not applied")
	}
	migrated := p.read("veritrellis.toml")
	for _, part := range []string{"# Added after the outage\nadd = {", "# slow on CI\nremove = {", "[profiles.tagged]", `"-tags=slow"`, "[profiles.view]", "[profiles.accept]", `evidence_type = "integration-test"`} {
		if !strings.Contains(migrated, part) {
			t.Errorf("missing %q:\n%s", part, migrated)
		}
	}
	for _, args := range [][]string{{}, {"--change-arguments", "--approve", plan.Approval}} {
		if again := p.migrate(args...); len(again.Groups) != 0 || again.Applied || p.read("veritrellis.toml") != migrated {
			t.Errorf("repeated migration: %+v", again)
		}
	}

	p.commit("Migrate profiles")
	after := previews()
	if len(before) != 3 || len(after) != len(before) {
		t.Fatalf("checks: %d before, %d after", len(before), len(after))
	}
	for name, old := range before {
		got := after[name]
		if name == "folder" {
			if !slices.Equal(got.Command[:len(got.Command)-1], old.Command[:len(old.Command)-1]) || got.Command[len(got.Command)-1] != cartPackage {
				t.Errorf("folder: %v became %v", old.Command, got.Command)
			}
		} else if !slices.Equal(got.Command, old.Command) {
			t.Errorf("%s: %v became %v", name, old.Command, got.Command)
		}
		if got.Selector != old.Selector || got.TimeoutSeconds != old.TimeoutSeconds {
			t.Errorf("%s: %+v became %+v", name, old, got)
		}
	}
}

func TestMigrationEvidence(t *testing.T) {
	p := legacyProject(t)
	verify := func() string {
		var plan struct{ Approval string }
		if err := json.Unmarshal([]byte(p.ok("verify", "--all", "--dry-run", "--format", "json")), &plan); err != nil {
			t.Fatal(err)
		}
		p.ok("verify", "--all", "--approve", plan.Approval)
		return plan.Approval
	}
	old := verify()
	plan := p.migrate("--change-arguments")
	p.ok("profiles", "migrate", "--change-arguments", "--approve", plan.Approval)
	p.commit("Migrate profiles")
	p.blocked("approval", "verify", "--all", "--approve", old)
	verify()

	var comparison struct {
		Checks []struct {
			Profile string
			Base    *int `json:"base_evidence"`
			Head    *int `json:"head_evidence"`
		}
	}
	output := p.ok("diff", "--base", "HEAD~1", "--format", "json")
	if err := json.Unmarshal([]byte(output), &comparison); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, check := range comparison.Checks {
		// Only an unchanged plan can use the evidence of the old configuration.
		if want := check.Profile != "folder"; check.Head == nil || (check.Base != nil) != want {
			t.Errorf("%s: base %v, head %v\n%s", check.Profile, check.Base, check.Head, output)
		}
		seen++
	}
	if seen != 3 {
		t.Errorf("compared %d checks: %s", seen, output)
	}
	history := p.ok("history", "ORD-001")
	if strings.Count(history, "folder") < 2 || strings.Count(history, "remove") < 2 {
		t.Errorf("earlier evidence is missing: %s", history)
	}
}
