package project

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestDockerProbeReportsSlowEngine(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Docker CLI is a shell script")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte("#!/bin/sh\nexec sleep 30\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	previous := dockerProbeTimeout
	dockerProbeTimeout = 100 * time.Millisecond
	t.Cleanup(func() { dockerProbeTimeout = previous })
	_, err := resolveDocker(context.Background(), "sha256:"+strings.Repeat("a", 64))
	if err == nil || !strings.HasPrefix(err.Error(), "BLOCKED: ") || !strings.Contains(err.Error(), "did not answer within") {
		t.Fatalf("unexpected error: %v", err)
	}
}
