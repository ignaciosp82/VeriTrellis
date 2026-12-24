package project

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const reusableLocal = `[security]
execution_mode="local"
allow_network=true
`

const reusableGo = `[reusable_profiles.unit]
command=["go"]
result_format="go-test-json"
timeout_seconds=30
[reusable_profiles.unit.checks]
first={selector="example.org/app/cart::TestAdd"}
second={selector="example.org/app/cart::TestRemove", timeout_seconds=90}
`

func readProfileFixture(t *testing.T, data string) (configuration, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), ConfigFile)
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, _, err := loadConfiguration(path, "example")
	return cfg, err
}

func TestReusableProfileExpansion(t *testing.T) {
	cfg, err := readProfileFixture(t, reusableLocal+reusableGo+`
[reusable_profiles.py]
command=["python"]
result_format="pytest"
timeout_seconds=60
checks.lookup={selector="tests/test_cart.py::test_get[empty]"}
[reusable_profiles.xml]
command=["runner","{report_dir}"]
result_format="junit-xml"
timeout_seconds=120
checks.total={selector="Cart::total"}
`)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Profiles) != 4 {
		t.Fatalf("profiles: %v", cfg.Profiles)
	}
	for _, tc := range []struct {
		name, selector string
		timeout        int
		args           []string
	}{
		{"first", "example.org/app/cart::TestAdd", 30, []string{"go", "test", "-json", "-count=1", "-run", "^TestAdd$", "example.org/app/cart"}},
		{"second", "example.org/app/cart::TestRemove", 90, []string{"go", "test", "-json", "-count=1", "-run", "^TestRemove$", "example.org/app/cart"}},
		{"lookup", "tests/test_cart.py::test_get[empty]", 60, []string{"python"}},
		{"total", "Cart::total", 120, []string{"runner", "{report_dir}"}},
	} {
		p := cfg.Profiles[tc.name]
		if p.Selector != tc.selector || p.TimeoutSeconds != tc.timeout || !slices.Equal(p.Command, tc.args) {
			t.Errorf("%s: %+v", tc.name, p)
		}
	}
	image := "sha256:" + strings.Repeat("a", 64)
	docker := strings.Replace(reusableGo, "command=", `image="`+image+"\"\ncommand=", 1)
	cfg, err = readProfileFixture(t, "[security]\nexecution_mode='docker'\n"+docker)
	if err != nil || cfg.Profiles["second"].Image != image {
		t.Fatalf("Docker inheritance: %v %v", cfg.Profiles, err)
	}
}

func TestReusableProfileValidation(t *testing.T) {
	for _, tc := range []struct{ from, to, want string }{
		{"timeout_seconds=30", "timeout_seconds=0", "timeout_seconds"},
		{"timeout_seconds=90", "timeout_seconds=86401", "timeout"},
		{"timeout_seconds=90", "timeout_seconds=0", "timeout"},
		{"timeout_seconds=90", "command=['other']", "command"},
		{"timeout_seconds=90", "image='other'", "image"},
		{"timeout_seconds=90", "allow_network=true", "allow_network"},
		{"command=", "unknown=true\ncommand=", "unknown"},
		{"command=", "image='tag'\ncommand=", "image"},
		{"go-test-json", "exit-code", "result_format"},
		{"[\"go\"]", "[]", "command"},
		{"[\"go\"]", "['go','test']", "executable"},
		{"TestAdd", "Test.*", "TestName"},
		{"example.org/app/cart", "-exec=bad", "TestName"},
		{"example.org/app/cart", "./...", "TestName"},
		{"go-test-json", "pytest", "Python"},
		{"example.org/app/cart::TestAdd", "::TestAdd", "selector"},
		{"local", "docker", "image"},
		{"allow_network=true", "allow_network=false", "BLOCKED"},
		{"[reusable_profiles.unit.checks]", "[reusable_profiles.unit.checks]\n[other]", "checks"},
	} {
		data := strings.Replace(reusableLocal+reusableGo, tc.from, tc.to, 1)
		_, err := readProfileFixture(t, data)
		if err == nil || !strings.Contains(err.Error(), "reusable_profiles.unit") || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q => %q: want %s, got %v", tc.from, tc.to, tc.want, err)
		}
	}
	for _, extra := range []string{"[profiles.first]\nselector='custom'", strings.ReplaceAll(reusableGo, "unit", "other")} {
		if _, err := readProfileFixture(t, reusableLocal+reusableGo+extra); err == nil || !strings.Contains(err.Error(), "duplicate profile") {
			t.Errorf("collision: %v", err)
		}
	}
}

func TestReusableProfileCompatibility(t *testing.T) {
	const custom = `[profiles.custom]
selector="custom"
command=["tool","--custom"]
timeout_seconds=10
`
	const legacy = `[profiles.first]
selector="example.org/app/cart::TestAdd"
command=["go","test","-json","-count=1","-run","^TestAdd$","example.org/app/cart"]
result_format="go-test-json"
timeout_seconds=30
`
	planFor := func(data string) (VerificationPlan, verificationProfile) {
		t.Helper()
		cfg, err := readProfileFixture(t, reusableLocal+custom+data)
		if err != nil {
			t.Fatal(err)
		}
		p, err := validateProfile(cfg, "custom")
		if err != nil || p.ResultFormat != "exit-code" || !slices.Equal(p.Command, []string{"tool", "--custom"}) {
			t.Fatalf("custom: %+v %v", p, err)
		}
		profile, err := resolveProfile(t.Context(), cfg, "first")
		if err != nil {
			t.Fatal(err)
		}
		criterion := CriterionDetails{ID: "C", Tests: []TestLink{{Selector: "example.org/app/cart::TestAdd", Source: "map.yaml"}}}
		plan, err := buildVerificationPlan("root", "head", defaultDatabase, RequirementDetails{ID: "R"}, criterion, "first", profile, nil)
		if err != nil {
			t.Fatal(err)
		}
		return plan, cfg.Profiles["first"]
	}
	old, declared := planFor(legacy)
	portable, strict := old.contextHashes(declared)
	local := HistoricalEvidence{planHash: old.Approval}
	imported := HistoricalEvidence{ImportedFrom: "ci", contextPortable: portable, contextStrict: strict}
	for _, same := range []bool{true, false} {
		data := reusableGo
		if !same {
			data = strings.Replace(data, "=30", "=31", 1)
		}
		plan, p := planFor(data)
		if local.matchesPlan(plan, p, "strict") != same || imported.matchesPlan(plan, p, "strict") != same || imported.matchesPlan(plan, p, "portable") != same {
			t.Errorf("unexpected evidence match for timeout %d", p.TimeoutSeconds)
		}
	}
}

// go test stops a binary after 10 minutes unless told otherwise, so a longer
// profile timeout must reach it. Shorter ones keep their recorded command.
func TestReusableGoLongTimeout(t *testing.T) {
	cfg, err := readProfileFixture(t, reusableLocal+`[reusable_profiles.unit]
command=["go"]
result_format="go-test-json"
timeout_seconds=1200
group_by_package=true
[reusable_profiles.unit.checks]
slow={selector="example.org/app/cart::TestSlow"}
large={selector="example.org/app/cart::TestLarge"}
quick={selector="example.org/app/cart::TestQuick", timeout_seconds=599}
`)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Profiles["slow"].Command; !slices.Equal(got, []string{"go", "test", "-json", "-count=1", "-timeout=1260s", "-run", "^TestSlow$", "example.org/app/cart"}) {
		t.Errorf("long timeout: %q", got)
	}
	if got := cfg.Profiles["quick"].Command; len(got) != 7 {
		t.Errorf("short timeout: %q", got)
	}
	var plans []VerificationPlan
	for _, name := range []string{"slow", "large"} {
		p := cfg.Profiles[name]
		plans = append(plans, VerificationPlan{groupable: p.groupable, Profile: name, Selector: p.Selector, Approval: name, Command: p.Command, ResultFormat: p.ResultFormat, TimeoutSeconds: p.TimeoutSeconds})
	}
	GroupChecks(plans)
	if len(plans[0].GroupSelectors()) != 2 || !slices.Contains(plans[0].Command, "^(TestLarge|TestSlow)$") || !slices.Contains(plans[0].Command, "-timeout=1260s") {
		t.Errorf("group: %+v", plans[0])
	}
}

// TestScopeWithoutExecutionMode names the missing setting instead of blaming
// the selector, as in a new project where vt profiles discover added a group.
func TestScopeWithoutExecutionMode(t *testing.T) {
	const scope = "[reusable_profiles.unit]\ncommand=[\"go\"]\nresult_format=\"go-test-json\"\nmatch_prefix=\"example.org/cart::\"\ntimeout_seconds=30\n"
	const selector = "example.org/cart::TestAdd"
	for settings, want := range map[string]string{
		"": `cannot run "example.org/cart::TestAdd": configure offline Docker execution or explicit trusted local mode`,
		"[security]\nexecution_mode=\"local\"\nallow_network=true\n": "",
	} {
		cfg, err := parseConfiguration([]byte(settings+scope), "shop")
		if err != nil {
			t.Fatal(err)
		}
		candidates, _, rejected := cfg.matchScopes(selector)
		if issue := cfg.selectionIssue(selector, candidates, rejected); issue != want {
			t.Errorf("%q: got %q, want %q", settings, issue, want)
		}
	}
}
