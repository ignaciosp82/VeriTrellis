package project

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
)

type goTestOutput struct {
	data      bytes.Buffer
	truncated bool
	limit     int
}

func (output *goTestOutput) Write(p []byte) (int, error) {
	limit := output.limit
	if limit == 0 {
		limit = 4 << 20
	}
	remaining := limit - output.data.Len()
	if len(p) > remaining {
		output.truncated = true
	}
	output.data.Write(p[:min(len(p), remaining)])
	return len(p), nil
}

func (output *goTestOutput) outcome(selector, processOutcome string) string {
	if output.truncated {
		return "ERROR"
	}
	pkg, test, _ := strings.Cut(selector, "::")
	scanner := bufio.NewScanner(bytes.NewReader(output.data.Bytes()))
	scanner.Buffer(make([]byte, 4096), 4<<20)
	result := "ERROR"
	for scanner.Scan() {
		var event struct{ Package, Test, Action string }
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return "ERROR"
		}
		if event.Package != pkg || event.Test != test {
			continue
		}
		switch event.Action {
		case "pass":
			if processOutcome == "PASSED" {
				result = "PASSED"
			}
		case "fail":
			return "FAILED"
		case "skip":
			result = "SKIPPED"
		}
	}
	if scanner.Err() != nil {
		return "ERROR"
	}
	return result
}
