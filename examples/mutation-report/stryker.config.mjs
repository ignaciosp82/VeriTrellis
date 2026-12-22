// vt creates VT_REPORT_DIR for each run and reads the JSON report from it.
export default {
  testRunner: 'tap',
  tap: { testFiles: ['*.test.mjs'] },
  mutate: ['discount.mjs'],
  coverageAnalysis: 'perTest',
  reporters: ['json', 'clear-text'],
  jsonReporter: { fileName: `${process.env.VT_REPORT_DIR ?? 'reports'}/mutation.json` },
};
