package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMissingDatabaseNamesInit(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "veritrellis.toml"), []byte("[project]\nname = \"Clone\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := run(t.Context(), []string{"status"}, func() (string, error) { return root, nil }, io.Discard)
	if err == nil || !strings.Contains(err.Error(), ".veritrellis/state.db does not exist here; run vt init to create it") {
		t.Fatalf("expected advice for a missing database, got %v", err)
	}
}
