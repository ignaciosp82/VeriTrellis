package project

import (
	"strings"
	"testing"
)

func TestEvidenceContextHashes(t *testing.T) {
	declared := verificationProfile{Selector: "smoke", Command: []string{"node", "--test"}, TimeoutSeconds: 30}
	plan := VerificationPlan{Root: "/ci/work", Revision: "abc", Requirement: "REQ-1", Criterion: "SC-1", Profile: "smoke",
		Selector: "smoke", MappingSources: []string{"mapping.yaml"}, CriterionContent: "Check", Command: []string{"/usr/bin/node", "--test"},
		ExecutableHash: "one", EnvironmentHash: "env-ci", Platform: "linux/amd64", criterionID: 7, database: "a.db"}
	portable, strict := plan.contextHashes(declared)

	// Workspace paths, environment, row IDs and the resolved path do not matter.
	moved := plan
	moved.Root, moved.EnvironmentHash, moved.criterionID, moved.database = `C:\work`, "env-laptop", 3, "b.db"
	moved.Command = []string{`C:\node\node.exe`, "--test"}
	if p, s := moved.contextHashes(declared); p != portable || s != strict {
		t.Fatal("context hashes depend on the workspace")
	}
	// Another executable or platform only changes the strict context.
	other := plan
	other.ExecutableHash, other.Platform = "two", "windows/amd64"
	if p, s := other.contextHashes(declared); p != portable || s == strict {
		t.Fatal("strict context ignores the executable")
	}
	// Declared settings and the criterion bind both contexts.
	slower := declared
	slower.TimeoutSeconds = 60
	changed := plan
	changed.CriterionContent = "Changed"
	if p, _ := plan.contextHashes(slower); p == portable {
		t.Fatal("portable context ignores the profile")
	}
	if p, _ := changed.contextHashes(declared); p == portable {
		t.Fatal("portable context ignores the criterion")
	}

	imported := HistoricalEvidence{ImportedFrom: "ci@abc", contextPortable: portable, contextStrict: strict}
	if !imported.matchesPlan(other, declared, matchPortable) || imported.matchesPlan(other, declared, matchStrict) ||
		!imported.matchesPlan(moved, declared, matchStrict) {
		t.Fatal("unexpected match policy")
	}
	local := HistoricalEvidence{planHash: "approval", contextPortable: portable, contextStrict: strict}
	if local.matchesPlan(moved, declared, matchPortable) {
		t.Fatal("local evidence must match the full plan")
	}
}

func TestEvidenceTrustConfiguration(t *testing.T) {
	_, public, err := GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	var cfg configuration
	cfg.Evidence.Trust.Keys = map[string]string{"ci": public}
	if err := cfg.validateEvidence(); err != nil || cfg.matchMode() != matchStrict {
		t.Fatal(err)
	}
	for _, broken := range []func(*configuration){
		func(c *configuration) { c.Evidence.Trust.Match = "loose" },
		func(c *configuration) { c.Evidence.Trust.Keys = map[string]string{"ci": "ed25519:short"} },
		func(c *configuration) { c.Evidence.Trust.Keys = map[string]string{"bad name": public} },
		func(c *configuration) { c.Project.ID = " padded" },
	} {
		copy := cfg
		broken(&copy)
		if err := copy.validateEvidence(); err == nil || strings.Contains(err.Error(), "bad name") {
			t.Fatal("accepted invalid configuration or echoed an invalid alias")
		}
	}
}

func TestMissingEvidenceApproval(t *testing.T) {
	if (HistoricalEvidence{}).matchesPlan(VerificationPlan{}, verificationProfile{}, matchStrict) {
		t.Fatal("missing approval matched")
	}
}
