package main

import (
	_ "embed"
	"html/template"
	"io"
	"strings"

	"veritrellis/internal/project"
)

//go:embed report.html
var reportHTML string

//go:embed dashboard.js
var dashboardJS string

//go:embed dashboard.css
var dashboardCSS string

type pilotResult struct {
	Title  string `json:"title"`
	Result string `json:"result"`
	Detail string `json:"detail"`
}

type htmlData struct {
	project.VerificationReport
	Pilots []pilotResult `json:"pilots,omitempty"`
}

var htmlReportTemplate = template.Must(template.New("report").Funcs(template.FuncMap{
	// Only trusted, embedded assets bypass contextual escaping.
	"dashboardJS":  func() template.JS { return template.JS(dashboardJS) },
	"dashboardCSS": func() template.CSS { return template.CSS(dashboardCSS) },
	"counts":       reportCounts,
	"context":      evidenceContext,
	"evidenceID":   reportEvidenceID,
	"join":         strings.Join,
	"impactChain":  impactChain,
	"impactReason": func(reason string) string { return strings.ReplaceAll(reason, "_", " ") },
}).Parse(reportHTML))

func writeHTMLReport(out io.Writer, report project.VerificationReport, pilots []pilotResult) error {
	return htmlReportTemplate.Execute(out, htmlData{report, pilots})
}
