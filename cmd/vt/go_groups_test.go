package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestGoGroupApproval(t *testing.T) {
	p := newRequestProject(t, selectorGo+"group_by_package=true\n")
	p.write("go.mod", "module example.org/cart\n\ngo 1.22\n")
	p.write("cart_test.go", `package cart
import "testing"
func TestAdd(t *testing.T) {}
func TestBuy(t *testing.T) {}
func TestBuyMore(t *testing.T) { t.Fatal("unselected") }
`)
	p.write("mapping.yaml", `requirements:
  - id: ORD-001
    criteria:
      - id: ORD-001-01
        files: [cart.go]
        tests: [example.org/cart::TestBuy]
      - id: ORD-001-02
        files: [cart.go]
        tests: [example.org/cart::TestAdd]
      - id: ORD-001-03
        tests: [example.org/cart::TestAdd]
`)
	p.commit("Declare Go batch")
	p.write("cart.go", "package cart\n")
	p.commit("Change two criteria")
	type preview struct {
		Checks   []previewCheck
		Approval string
	}
	read := func(args ...string) preview {
		t.Helper()
		var batch preview
		out := p.ok(append([]string{"verify", "--dry-run", "--format", "json"}, args...)...)
		if err := json.Unmarshal([]byte(out), &batch); err != nil || batch.Approval == "" {
			t.Fatalf("invalid preview %v %s", err, out)
		}
		return batch
	}
	for _, mode := range []string{"--all", "--changed"} {
		batch := read(mode)
		isolated := read(mode, "--isolated")
		if len(batch.Checks) < 2 || len(batch.Checks) != len(isolated.Checks) || batch.Approval == isolated.Approval {
			t.Fatalf("selection %s: %+v", mode, batch)
		}
		for i, check := range batch.Checks {
			if !slices.Equal(check.GoGroup, []string{"example.org/cart::TestAdd", "example.org/cart::TestBuy"}) || !slices.Contains(check.Command, "^(TestAdd|TestBuy)$") || len(isolated.Checks[i].GoGroup) != 0 {
				t.Fatalf("%s: %+v", mode, check)
			}
		}
		if out := p.ok("verify", mode, "--dry-run"); !strings.Contains(out, "Go group:") || !strings.Contains(out, "^(TestAdd|TestBuy)$") {
			t.Fatal(out)
		}
		p.blocked("BLOCKED", "verify", mode, "--isolated", "--approve", batch.Approval)
		p.blocked("BLOCKED", "verify", mode, "--approve", isolated.Approval)
	}
	single, _ := selectorPreview(t, p, "--requirement", "ORD-001", "--criterion", "ORD-001-01")
	if len(single.GoGroup) != 0 || !slices.Contains(single.Command, "^TestBuy$") {
		t.Fatal(single)
	}
	if len(p.evidence()) != 0 {
		t.Fatal("preview or stale approval recorded evidence")
	}
	batch := read("--all")
	if out := p.ok("verify", "--all", "--approve", batch.Approval); !strings.Contains(out, "Ran 1 distinct check command for 3 checks") {
		t.Fatal(out)
	}
	evidence := p.evidence()
	if len(evidence) != 3 {
		t.Fatalf("evidence: %+v", evidence)
	}
	for _, item := range evidence {
		if item.Result != "PASSED" {
			t.Fatal(item)
		}
	}
	if out := p.ok("status"); !strings.Contains(out, "VERIFIED") {
		t.Fatal(out)
	}
	p.write("cart.go", "package cart\n// revision\n")
	p.commit("Invalidate approval")
	p.blocked("BLOCKED", "verify", "--all", "--approve", batch.Approval)
}

// approveAll previews a full batch and returns its approval.
func approveAll(t *testing.T, p requestProject) string {
	t.Helper()
	var batch struct{ Approval string }
	if err := json.Unmarshal([]byte(p.ok("verify", "--all", "--dry-run", "--format", "json")), &batch); err != nil || batch.Approval == "" {
		t.Fatalf("no batch approval: %v", err)
	}
	return batch.Approval
}

func TestGoGroupMixedEvidence(t *testing.T) {
	p := newRequestProject(t, selectorGo+"group_by_package=true\n")
	p.write("openspec/specs/orders/spec.md", "## Requirements\n\n### Requirement: ORD-001 Orders\n\n"+
		"#### Scenario: ORD-001-01 Pass\n\n#### Scenario: ORD-001-02 Fail\n\n#### Scenario: ORD-001-03 Skip\n\n#### Scenario: ORD-001-04 Absent\n\n#### Scenario: ORD-001-05 Shared pass\n")
	mapping := "requirements:\n  - id: ORD-001\n    criteria:\n"
	for i, test := range []string{"TestPass", "TestFail", "TestSkip", "TestAbsent", "TestPass"} {
		mapping += fmt.Sprintf("      - id: ORD-001-%02d\n        tests: [example.org/cart::%s]\n", i+1, test)
	}
	p.write("mapping.yaml", mapping)
	p.write("go.mod", "module example.org/cart\n\ngo 1.22\n")
	p.write("cart_test.go", `package cart
import "testing"
func TestPass(t *testing.T) { t.Run("TestFail", func(t *testing.T) {}) }
func TestFail(t *testing.T) { t.Run("TestPass", func(t *testing.T) { t.Fatal("broken") }) }
func TestSkip(t *testing.T) { t.Skip("later") }
func TestPassNot(t *testing.T) { t.Fatal("unselected") }
`)
	p.commit("Mixed package")
	p.ok("requirements", "import", "--apply")
	verify := func(ctx context.Context) (string, error) {
		t.Helper()
		var out bytes.Buffer
		err := run(ctx, []string{"verify", "--all", "--approve", approveAll(t, p)}, func() (string, error) { return p.root, nil }, &out)
		return out.String(), err
	}
	results := func() string {
		t.Helper()
		var names []string
		for _, item := range p.evidence() {
			names = append(names, item.Result)
		}
		return strings.Join(names, " ")
	}
	out, err := verify(t.Context())
	if err == nil || !strings.Contains(out, "Ran 1 distinct check command for 5 checks") || !strings.Contains(err.Error(), "3 of 5") {
		t.Fatalf("%v %s", err, out)
	}
	if got := results(); got != "PASSED FAILED SKIPPED ERROR PASSED" {
		t.Fatal(got)
	}
	ids := make(map[int64]bool)
	for _, item := range p.evidence() {
		ids[item.ID] = true
	}
	if len(ids) != 5 {
		t.Fatalf("evidence identifiers %v", ids)
	}
	history, report := p.ok("history", "ORD-001"), p.ok("report", "--format", "markdown")
	for _, test := range []string{"TestPass", "TestFail", "TestSkip", "TestAbsent"} {
		if !strings.Contains(history, "example.org/cart::"+test) || !strings.Contains(report, "example.org/cart::"+test) {
			t.Fatalf("%s is not linked\n%s\n%s", test, history, report)
		}
	}

	p.write("cart_test.go", "package cart\nfunc TestPass(\n")
	p.commit("Break compilation")
	if out, err := verify(t.Context()); err == nil || strings.Count(out, "Result: ERROR") != 5 {
		t.Fatalf("compilation: %v %s", err, out)
	}

	// The slow package outlives a stopped go command for a moment.
	p.write("cart_test.go", `package cart
import ("os"; "testing"; "time")
func TestMain(m *testing.M) { code := m.Run(); time.Sleep(4 * time.Second); os.Exit(code) }
func TestPass(t *testing.T) {}
`)
	p.configure(strings.Replace(selectorGo, "= 30", "= 2", 1) + "group_by_package=true\n")
	p.commit("Slow package")
	defer time.Sleep(4 * time.Second)
	before := len(p.evidence())
	if out, err := verify(t.Context()); err == nil || strings.Count(out, "Result: TIMEOUT") != 5 {
		t.Fatalf("timeout: %v %s", err, out)
	}
	if got := len(p.evidence()) - before; got != 5 {
		t.Fatalf("timeout recorded %d results", got)
	}
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(1500*time.Millisecond, cancel)
	if out, err := verify(ctx); err == nil || strings.Contains(out, "Result:") || len(p.evidence()) != before+5 {
		t.Fatalf("interruption recorded evidence: %v %s", err, out)
	}
}
