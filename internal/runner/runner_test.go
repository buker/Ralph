package runner

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/buker/ralph/internal/config"
)

func TestOutputLine(t *testing.T) {
	now := time.Now()
	ol := OutputLine{
		Line:      "test output",
		Timestamp: now,
		IsError:   false,
	}

	if ol.Line != "test output" {
		t.Errorf("expected Line 'test output', got '%s'", ol.Line)
	}
	if ol.IsError {
		t.Error("expected IsError to be false")
	}
	if ol.Timestamp != now {
		t.Error("expected Timestamp to match")
	}
}

func TestNewRunner(t *testing.T) {
	_ = config.Init()
	// Clean up .ralph directory after test
	defer func() { _ = os.RemoveAll(".ralph") }()

	r, err := NewRunner()
	if err != nil {
		t.Fatalf("NewRunner() returned error: %v", err)
	}
	defer func() { _ = r.Close() }()

	// Verify log file was created
	if r.LogFile == "" {
		t.Error("expected LogFile to be set")
	}

	// Verify logs directory exists
	if _, err := os.Stat(".ralph/logs"); os.IsNotExist(err) {
		t.Error("logs directory should exist")
	}

	// Verify log file exists
	if _, err := os.Stat(r.LogFile); os.IsNotExist(err) {
		t.Errorf("log file '%s' should exist", r.LogFile)
	}

	// Verify log file naming convention
	base := filepath.Base(r.LogFile)
	if len(base) < 10 || base[:6] != "ralph-" {
		t.Errorf("log file name '%s' doesn't match expected pattern", base)
	}
}

func TestRunner_GetLogFile(t *testing.T) {
	_ = config.Init()
	defer func() { _ = os.RemoveAll(".ralph") }()

	r, err := NewRunner()
	if err != nil {
		t.Fatalf("NewRunner() returned error: %v", err)
	}
	defer func() { _ = r.Close() }()

	logFile := r.GetLogFile()
	if logFile != r.LogFile {
		t.Errorf("GetLogFile() = '%s', want '%s'", logFile, r.LogFile)
	}
}

func TestRunner_Close(t *testing.T) {
	_ = config.Init()
	defer func() { _ = os.RemoveAll(".ralph") }()

	r, err := NewRunner()
	if err != nil {
		t.Fatalf("NewRunner() returned error: %v", err)
	}

	// Close should not error
	err = r.Close()
	if err != nil {
		t.Errorf("Close() returned error: %v", err)
	}

	// Close again should not error (nil check)
	r.logWriter = nil
	err = r.Close()
	if err != nil {
		t.Errorf("Close() on nil writer returned error: %v", err)
	}
}

func TestRunner_Stop(t *testing.T) {
	_ = config.Init()
	defer func() { _ = os.RemoveAll(".ralph") }()

	r, err := NewRunner()
	if err != nil {
		t.Fatalf("NewRunner() returned error: %v", err)
	}
	defer func() { _ = r.Close() }()

	// Stop with nil cancelFunc should not panic
	r.Stop()

	// This just ensures the method doesn't panic
}

func TestRunner_writeToLog(t *testing.T) {
	_ = config.Init()
	defer func() { _ = os.RemoveAll(".ralph") }()

	r, err := NewRunner()
	if err != nil {
		t.Fatalf("NewRunner() returned error: %v", err)
	}

	// Write something
	r.writeToLog("test message\n")
	_ = r.Close()

	// Read the log file and verify
	content, err := os.ReadFile(r.LogFile)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	if string(content) != "test message\n" {
		t.Errorf("expected 'test message\\n', got '%s'", string(content))
	}
}

func TestRunner_writeToLog_NilWriter(t *testing.T) {
	r := &Runner{
		logWriter: nil,
	}

	// Should not panic with nil writer
	r.writeToLog("test")
}

func TestDefaultPromptPath(t *testing.T) {
	_ = config.Init()
	promptPath := config.GetPromptPath()
	if promptPath != "PROMPT.MD" {
		t.Errorf("expected default prompt path 'PROMPT.MD', got '%s'", promptPath)
	}
}

func TestNewRunner_CreatesLogsDir(t *testing.T) {
	_ = config.Init()
	// Remove .ralph directory if it exists
	_ = os.RemoveAll(".ralph")
	defer func() { _ = os.RemoveAll(".ralph") }()

	r, err := NewRunner()
	if err != nil {
		t.Fatalf("NewRunner() returned error: %v", err)
	}
	defer func() { _ = r.Close() }()

	info, err := os.Stat(".ralph/logs")
	if err != nil {
		t.Fatalf("failed to stat logs directory: %v", err)
	}

	if !info.IsDir() {
		t.Error("logs should be a directory")
	}
}

func TestNewRunner_MultipleInstances(t *testing.T) {
	_ = config.Init()
	defer func() { _ = os.RemoveAll(".ralph") }()

	r1, err := NewRunner()
	if err != nil {
		t.Fatalf("NewRunner() 1 returned error: %v", err)
	}
	defer func() { _ = r1.Close() }()

	// Small delay to ensure different timestamp
	time.Sleep(time.Second)

	r2, err := NewRunner()
	if err != nil {
		t.Fatalf("NewRunner() 2 returned error: %v", err)
	}
	defer func() { _ = r2.Close() }()

	if r1.LogFile == r2.LogFile {
		t.Error("two runners should have different log files")
	}
}
