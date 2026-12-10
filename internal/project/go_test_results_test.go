package project

import "testing"

func TestGoTestOutputRequiresSelectedEvent(t *testing.T) {
	for _, tt := range []struct {
		name, event, process, want string
	}{
		{"matched", `{"Package":"sample","Test":"TestExpected","Action":"pass"}`, "PASSED", "PASSED"},
		{"not run", `{"Package":"sample","Action":"pass"}`, "PASSED", "ERROR"},
		{"skipped", `{"Package":"sample","Test":"TestExpected","Action":"skip"}`, "PASSED", "SKIPPED"},
		{"failed", `{"Package":"sample","Test":"TestExpected","Action":"fail"}`, "FAILED", "FAILED"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var output goTestOutput
			output.Write([]byte(tt.event + "\n"))
			if got := output.outcome("sample::TestExpected", tt.process); got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}
