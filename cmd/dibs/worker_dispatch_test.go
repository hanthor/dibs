package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/hivecommons/dibs/pkg/intake"
)

// Production re-executes the dibs binary as the extraction worker, so main()
// must dispatch intake.WorkerCommand before doing anything else. The pkg/intake
// tests dispatch from their own TestMain and cannot catch a broken main().
func TestMainDispatchesExtractWorker(t *testing.T) {
	const marker = "DIBS_TEST_MAIN_EXTRACT_WORKER"
	if os.Getenv(marker) == "1" {
		os.Args = []string{"dibs", intake.WorkerCommand, ".txt"}
		main() // exits the process
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMainDispatchesExtractWorker$")
	// An unusable address and data dir make a main() that falls through to
	// the server fail at once instead of serving until the timeout.
	cmd.Env = append(os.Environ(), marker+"=1", "DIBS_ADDR=invalid", "DATA_DIR="+t.TempDir())
	cmd.Stdin = strings.NewReader("plain idea")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("worker: %v (stderr %q)", err, stderr.String())
	}
	if got := stdout.String(); got != "plain idea" {
		t.Fatalf("worker stdout = %q, want %q (stderr %q)", got, "plain idea", stderr.String())
	}
}
