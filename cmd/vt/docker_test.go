package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyBlocksUnavailableDocker(t *testing.T) {
	root := t.TempDir()
	cfg := `
[security]
execution_mode = "docker"
allow_network = false

[profiles.unavailable]
image = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
selector = "unavailable"
command = ["docker-unavailable-test-must-not-run"]
timeout_seconds = 10
`
	if err := os.WriteFile(filepath.Join(root, "veritrellis.toml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	err := run(context.Background(), []string{
		"verify", "--requirement", "REQ-001", "--criterion", "SC-001", "--profile", "unavailable", "--approve", "invalid",
	}, func() (string, error) { return root, nil }, &output)
	if err == nil || !strings.Contains(err.Error(), "BLOCKED:") || strings.Contains(output.String(), "Evidence:") {
		t.Fatalf("expected verification to fail closed, got %v\n%s", err, output.String())
	}
	if _, err := os.Stat(filepath.Join(root, ".veritrellis")); !os.IsNotExist(err) {
		t.Fatalf("blocked verification wrote state or could not inspect it: %v", err)
	}
}
