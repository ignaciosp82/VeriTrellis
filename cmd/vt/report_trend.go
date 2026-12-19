package main

import (
	"fmt"
	"strings"

	"veritrellis/internal/project"
)

// Chart geometry in SVG user units. The SVG scales to its container through its viewBox.
const (
	chartWidth   = 640.0
	chartHeight  = 240.0
	chartLeft    = 40.0
	chartRight   = 12.0
	chartTop     = 30.0
	chartBottom  = 34.0
	chartMaxTags = 8
)

// trendSeries lists the requirement states the chart draws, in legend order, with the status
// colors of docs/style-guide.md. Partially verified lines are dashed so equal values stay apart.
var trendSeries = []struct{ state, english, spanish, color, dash string }{
	{"VERIFIED", "Verified", "Verificados", "#11a389", ""},
	{"PARTIALLY_VERIFIED", "Partially verified", "Parcialmente verificados", "#1769aa", "6 4"},
	{"FAILED", "Failed", "Fallidos", "#c53030", ""},
	{"NO_EVIDENCE", "Without evidence", "Sin evidencia", "#6b7280", "2 4"},
}

// trendView renders one chart in the language of the surrounding view.
type trendView struct {
	*trendChart
	Spanish bool
}

func viewTrend(trend *project.VerificationTrend, language string) *trendView {
	chart := buildTrendChart(trend)
	if chart == nil {
		return nil
	}
	return &trendView{chart, language == "es"}
}

type trendChart struct {
	Width, Height       float64
	Left, Right, Bottom float64
	Ticks               []trendTick
	Columns             []trendColumn
	Series              []trendLine
}

type trendTick struct {
	Y     float64
	Value int
}

type trendColumn struct {
	X, BandX, BandWidth float64
	Label               string
	Revision, Subject   string
	Total               int
	Counts              map[string]int
	Gap                 bool
	Regressions         string
	Recoveries          string
}

type trendLine struct {
	State, English, Spanish string
	Color, Dash             string
	Path                    string
	Points                  []trendPoint
}

type trendPoint struct {
	X, Y         float64
	Value, Total int
	Revision     string
}

// buildTrendChart lays out a VerificationTrend without changing its values. Gap revisions get a
// shaded band and no points, and lines never join points across a gap.
func buildTrendChart(trend *project.VerificationTrend) *trendChart {
	if trend == nil || len(trend.Revisions) == 0 {
		return nil
	}
	chart := &trendChart{Width: chartWidth, Height: chartHeight, Left: chartLeft, Right: chartWidth - chartRight,
		Bottom: chartHeight - chartBottom}
	top := 1
	for _, revision := range trend.Revisions {
		top = max(top, revision.Total)
	}
	ticks := trendTicks(top)
	// The axis ends on the last gridline, so gridlines stay evenly spaced.
	top = ticks[len(ticks)-1]
	y := func(value int) float64 { return chart.Bottom - float64(value)/float64(top)*(chart.Bottom-chartTop) }
	for _, value := range ticks {
		chart.Ticks = append(chart.Ticks, trendTick{Y: y(value), Value: value})
	}
	step := (chart.Right - chart.Left) / float64(len(trend.Revisions))
	every := (len(trend.Revisions) + chartMaxTags - 1) / chartMaxTags
	for i, revision := range trend.Revisions {
		column := trendColumn{X: chart.Left + step*(float64(i)+0.5), BandX: chart.Left + step*float64(i), BandWidth: step,
			Revision: shortRevision(revision.Revision), Subject: revision.Subject, Total: revision.Total, Counts: revision.Counts,
			Gap: revision.Gap, Regressions: strings.Join(revision.Regressions, ", "), Recoveries: strings.Join(revision.Recoveries, ", ")}
		if (len(trend.Revisions)-1-i)%every == 0 {
			column.Label = column.Revision[:min(7, len(column.Revision))]
		}
		chart.Columns = append(chart.Columns, column)
	}
	for _, series := range trendSeries {
		line := trendLine{State: series.state, English: series.english, Spanish: series.spanish, Color: series.color, Dash: series.dash}
		var path strings.Builder
		joined := false
		for i, revision := range trend.Revisions {
			if revision.Gap {
				joined = false
				continue
			}
			point := trendPoint{X: chart.Columns[i].X, Y: y(revision.Counts[series.state]), Value: revision.Counts[series.state],
				Total: revision.Total, Revision: chart.Columns[i].Revision}
			command := "M"
			if joined {
				command = "L"
			}
			fmt.Fprintf(&path, "%s%.1f %.1f", command, point.X, point.Y)
			joined = true
			line.Points = append(line.Points, point)
		}
		line.Path = path.String()
		chart.Series = append(chart.Series, line)
	}
	return chart
}

// trendTicks returns at most five evenly spaced whole-number gridlines from zero to the first
// multiple of the step that reaches top.
func trendTicks(top int) []int {
	step := max(1, (top+3)/4)
	var ticks []int
	for value := 0; ; value += step {
		ticks = append(ticks, value)
		if value >= top {
			return ticks
		}
	}
}
