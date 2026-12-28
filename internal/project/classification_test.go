package project

import (
	"context"
	"database/sql"
	"testing"
)

func TestLegacyEvidenceClassification(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err = migrate(ctx, conn, "demo"); err != nil {
		t.Fatal(err)
	}
	_, err = conn.ExecContext(ctx, `
	ALTER TABLE verification_evidence DROP COLUMN mutation_json; `+dropHistorySchema+` DROP TABLE agent_request;
	ALTER TABLE verification_evidence DROP COLUMN scan_json;
	ALTER TABLE verification_evidence DROP COLUMN failure_kind;
	DROP INDEX verification_evidence_uid;
	DROP INDEX manual_evidence_uid;
	ALTER TABLE verification_evidence DROP COLUMN evidence_uid;
	ALTER TABLE verification_evidence DROP COLUMN context_portable;
	ALTER TABLE verification_evidence DROP COLUMN context_strict;
	ALTER TABLE verification_evidence DROP COLUMN imported_from;
	ALTER TABLE manual_evidence DROP COLUMN evidence_uid;
	ALTER TABLE manual_evidence DROP COLUMN imported_from;
	DROP TABLE import_membership;
    ALTER TABLE requirement DROP COLUMN retired;
    ALTER TABLE criterion DROP COLUMN retired;
    ALTER TABLE verification_evidence DROP COLUMN evidence_type;
	ALTER TABLE verification_evidence DROP COLUMN evidence_origin;
	PRAGMA user_version=4;
	INSERT INTO verification_evidence(criterion_id,revision,selector,profile,plan_hash,environment_hash,command_json,result,duration_ms)
	VALUES(1,'old','test','smoke','plan','env','[]','PASSED',1)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []int{4, schemaVersion} {
		if version == schemaVersion {
			if err = migrate(ctx, conn, "demo"); err != nil {
				t.Fatal(err)
			}
		}
		rows := []CriterionDetails{{rowID: 1}}
		if err = readEvidence(ctx, conn, []*CriterionDetails{&rows[0]}, version); err != nil {
			t.Fatal(err)
		}
		e := rows[0].Evidence[0]
		if e.evidenceType != "unclassified" || e.origin != "unknown" || e.Result != "PASSED" {
			t.Fatal(e)
		}
		// The upgrade assigns stable identifiers to existing evidence.
		if version == schemaVersion && !evidenceUID.MatchString(e.uid) {
			t.Fatalf("missing stable identifier: %q", e.uid)
		}
	}
}

func TestEvidenceSupport(t *testing.T) {
	s := ReportSummary{EvidenceTypes: map[string]int{}}
	verified := CriterionStatus{State: stateVerified}
	test := ReportEvidence{EvidenceClassification: classifyEvidence("test", "local", true, "b", "b", &s), Current: true, Result: "PASSED"}
	receipt := ReportEvidence{EvidenceClassification: classifyEvidence("receipt", "gitlab-ci", true, "b", "b", &s), Current: true, Result: "PASSED"}
	s.countSupport(ReportCriterion{CriterionStatus: verified, Evidence: []ReportEvidence{test, test, receipt, receipt}})
	s.countSupport(ReportCriterion{CriterionStatus: verified, ManualHistory: []ReportManualReview{{Current: true, ManualEvidence: ManualEvidence{Result: "PASSED"}}}})
	test.Current = false
	s.countSupport(ReportCriterion{CriterionStatus: verified, Evidence: []ReportEvidence{test}})
	s.countSupport(ReportCriterion{CriterionStatus: CriterionStatus{State: "FAILED"}, Evidence: []ReportEvidence{receipt}})
	if s.DirectTestCriteria != 1 || s.ExternalOrManualCriteria != 2 || s.MixedSupportCriteria != 1 || receipt.Freshness != "reused" || s.EvidenceTypes["receipt"] != 1 {
		t.Fatal(s)
	}
	if classifyEvidence("test", "local", false, "a", "b", &s).Freshness != "historical" || classifyEvidence("test", "local", false, "b", "b", &s).Freshness != "stale" {
		t.Fatal("freshness")
	}
	if kind, _ := (VerificationPlan{ResultFormat: "exit-code"}).evidenceSource(); kind != "unclassified" {
		t.Fatal(kind)
	}
	if (verificationProfile{EvidenceType: "manual"}).validateEvidence() == nil {
		t.Fatal("manual classification accepted")
	}
}
