package main

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"veritrellis/internal/project"
)

func TestTrendChart(t *testing.T) {
	const attack = "</title><script>alert(1)</script>"
	revision := func(hash string, verified, failed, none int, gap bool) project.TrendRevision {
		return project.TrendRevision{Revision: hash, Subject: attack, Scope: project.ScopeSnapshot, Total: verified + failed + none, Gap: gap,
			Counts:      map[string]int{"VERIFIED": verified, "PARTIALLY_VERIFIED": 0, "FAILED": failed, "NO_EVIDENCE": none},
			Regressions: []string{}, Recoveries: []string{}, Added: []project.ScopeChange{}, Removed: []project.ScopeChange{}}
	}
	trend := project.VerificationTrend{Head: strings.Repeat("e", 40), Path: "first-parent", Limit: 10, Revisions: []project.TrendRevision{
		revision(strings.Repeat("a", 40), 2, 0, 0, false),
		revision(strings.Repeat("b", 40), 1, 1, 0, false),
		revision(strings.Repeat("c", 40), 0, 0, 2, true),
		revision(strings.Repeat("d", 40), 2, 0, 0, false),
	}}
	trend.Revisions[1].Regressions = []string{"REQ-1"}
	trend.Revisions[3].Recoveries = []string{"REQ-1"}

	chart := buildTrendChart(&trend)
	verified := chart.Series[0]
	if verified.State != "VERIFIED" || len(verified.Points) != 3 || strings.Count(verified.Path, "M") != 2 || strings.Count(verified.Path, "L") != 1 {
		t.Fatalf("the verified line must break at the gap: %+v", verified)
	}
	for _, line := range chart.Series {
		for _, point := range line.Points {
			if point.X == chart.Columns[2].X {
				t.Fatalf("%s draws a value at the gap", line.State)
			}
		}
	}
	if top := chart.Ticks[len(chart.Ticks)-1]; top.Value != 2 || top.Y != chartTop || chart.Ticks[0].Value != 0 || chart.Ticks[0].Y != chart.Bottom {
		t.Fatalf("unexpected scale: %+v", chart.Ticks)
	}
	if verified.Points[1].Value != 1 || chart.Series[2].Points[1].Value != 1 || verified.Points[1].Y != (chartTop+chart.Bottom)/2 {
		t.Fatalf("points must keep the trend values: %+v", verified.Points)
	}
	if buildTrendChart(nil) != nil || buildTrendChart(&project.VerificationTrend{}) != nil {
		t.Fatal("an empty trend has no chart")
	}
	for top, want := range map[int][]int{1: {0, 1}, 9: {0, 3, 6, 9}, 121: {0, 31, 62, 93, 124}} {
		if ticks := trendTicks(top); !reflect.DeepEqual(ticks, want) {
			t.Fatalf("ticks for %d: got %v, want %v", top, ticks, want)
		}
	}

	var out strings.Builder
	report := project.VerificationReport{Project: "trend", Requirements: []project.ReportRequirement{}}
	if err := writeHTMLReport(&out, report, nil, &trend); err != nil {
		t.Fatal(err)
	}
	page := out.String()
	if strings.Contains(page, attack) || strings.Contains(page, "ZgotmplZ") || strings.Count(page, "<script") != 2 {
		t.Fatal("unexpected executable or rejected content")
	}
	for _, detail := range []string{`id="trend"`, `id="trendBox"`, `href="#trend"`, "Verification trend", "Tendencia de verificación",
		"Regression: REQ-1", "Recovery: REQ-1", "Regresión: REQ-1", "Recuperación: REQ-1", "<td>1 of 2</td>", "Gap. ",
		"vt history --trend --limit 10 --format json"} {
		if !strings.Contains(page, detail) {
			t.Fatalf("HTML misses %q", detail)
		}
	}
	// One gap band in the dashboard and one in the full report.
	if count := strings.Count(page, `class="trend-gap"`); count != 2 {
		t.Fatalf("want 2 gap bands, got %d", count)
	}
	_, tail, _ := strings.Cut(page, `<script type="application/json" id="data">`)
	raw, _, _ := strings.Cut(tail, "</script>")
	var data htmlData
	if err := json.Unmarshal([]byte(raw), &data); err != nil || !reflect.DeepEqual(data.Trend, &trend) {
		t.Fatalf("dashboard data must carry the trend: %v", err)
	}

	out.Reset()
	if err := writeHTMLReport(&out, report, nil, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), `class="trend-chart"`) || strings.Contains(out.String(), `"trend":`) {
		t.Fatal("the trend section is optional")
	}

	for _, args := range [][]string{{"report", "--trend", "5"}, {"report", "--format", "json", "--trend", "5"}, {"report", "--format", "html", "--trend", "0"}, {"report", "--format", "html", "--trend", "1001"}} {
		var output bytes.Buffer
		if err := run(context.Background(), args, func() (string, error) { return t.TempDir(), nil }, &output); err == nil {
			t.Fatalf("vt %v should fail", args)
		}
	}
}
