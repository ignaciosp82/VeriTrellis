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

var htmlReportTemplate = template.Must(template.New("report").Funcs(template.FuncMap{
	"counts":     reportCounts,
	"context":    evidenceContext,
	"evidenceID": reportEvidenceID,
	"join":       strings.Join,
}).Parse(reportHTML))

func writeHTMLReport(out io.Writer, report project.VerificationReport) error {
	return htmlReportTemplate.Execute(out, report)
}
