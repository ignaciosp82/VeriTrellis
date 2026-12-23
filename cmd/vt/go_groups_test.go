package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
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
