## 1. Chart
- [x] 1.1 Add `--trend <n>` to `vt report`, HTML only, reading the same trend as `vt history --trend`
- [x] 1.2 Lay out an inline SVG with gaps as shaded columns, broken lines and regression and recovery markers
- [x] 1.3 Show the chart in the dashboard summary and in a full-report section with a value table

## 2. Validation and documentation
- [x] 2.1 Test that the chart values match `vt history --trend --format json`, gaps are not interpolated and text stays inert
- [x] 2.2 Document the CLI page, README, DESIGN 13.6 and site
- [x] 2.3 Map the scenarios in specs/test-mappings.yaml
