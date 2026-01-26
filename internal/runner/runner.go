package runner

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/buker/ralph/internal/config"
)

// cleanupOldLogs removes old log files, keeping only the most recent 'keep' files
func cleanupOldLogs(logsDir string, keep int) {
	entries, err := os.ReadDir(logsDir)
	if err != nil {
		return
	}

	// Filter for ralph log files
	var logFiles []os.DirEntry
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), "ralph-") && strings.HasSuffix(entry.Name(), ".log") {
			logFiles = append(logFiles, entry)
		}
	}

	// If we have fewer than or equal to 'keep' files, nothing to do
	if len(logFiles) <= keep {
		return
	}

	// Sort by name (timestamps in name ensure chronological order)
	sort.Slice(logFiles, func(i, j int) bool {
		return logFiles[i].Name() < logFiles[j].Name()
	})

	// Delete oldest files, keeping the last 'keep' files
	for i := 0; i < len(logFiles)-keep; i++ {
		_ = os.Remove(filepath.Join(logsDir, logFiles[i].Name()))
	}
}

// OutputLine represents a line of output from Claude
type OutputLine struct {
	Line      string
	Timestamp time.Time
	IsError   bool
}

// Runner handles Claude CLI execution
type Runner struct {
	LogFile    string
	logWriter  *os.File
	cmd        *exec.Cmd
	cancelFunc context.CancelFunc
	running    bool
	runningMu  sync.RWMutex
}

// NewRunner creates a new runner with a timestamped log file
func NewRunner() (*Runner, error) {
	// Create logs directory if it doesn't exist
	logsDir := config.GetLogsPath()
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create logs directory: %w", err)
	}

	// Clean up old log files, keeping only the last 3
	cleanupOldLogs(logsDir, 3)

	// Create timestamped log file
	timestamp := time.Now().Format("2006-01-02-150405")
	logFile := filepath.Join(logsDir, fmt.Sprintf("ralph-%s.log", timestamp))

	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return nil, fmt.Errorf("failed to create log file: %w", err)
	}

	return &Runner{
		LogFile:   logFile,
		logWriter: f,
	}, nil
}

// Run executes Claude CLI and streams output to the provided channel
func (r *Runner) Run(ctx context.Context, outputChan chan<- OutputLine) error {
	// Mark as running
	r.runningMu.Lock()
	r.running = true
	r.runningMu.Unlock()
	defer func() {
		r.runningMu.Lock()
		r.running = false
		r.runningMu.Unlock()
	}()

	// Get prompt from config (with fallback)
	prompt, err := config.GetPrompt()
	if err != nil {
		return fmt.Errorf("failed to get prompt: %w", err)
	}

	// Create cancellable context
	ctx, r.cancelFunc = context.WithCancel(ctx)

	// Build command from config template
	cmdArgs := config.BuildCommand(prompt)
	if len(cmdArgs) < 1 {
		return fmt.Errorf("invalid command configuration")
	}
	r.cmd = exec.CommandContext(ctx, cmdArgs[0], cmdArgs[1:]...)

	// Get stdout and stderr pipes
	stdout, err := r.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to get stdout pipe: %w", err)
	}

	stderr, err := r.cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to get stderr pipe: %w", err)
	}

	// Start the command
	if err := r.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start claude: %w", err)
	}

	// Log start time
	r.writeToLog(fmt.Sprintf("=== Claude started at %s ===\n", time.Now().Format(time.RFC3339)))

	// Use WaitGroup to ensure goroutines complete before returning
	var wg sync.WaitGroup
	wg.Add(2)

	// Stream stdout
	go func() {
		defer wg.Done()
		r.streamOutput(stdout, outputChan, false)
	}()

	// Stream stderr
	go func() {
		defer wg.Done()
		r.streamOutput(stderr, outputChan, true)
	}()

	// Wait for command to complete
	err = r.cmd.Wait()

	// Wait for output goroutines to finish processing
	wg.Wait()

	// Log end time
	r.writeToLog(fmt.Sprintf("\n=== Claude finished at %s ===\n", time.Now().Format(time.RFC3339)))

	return err
}

// streamOutput reads from a reader and sends lines to the output channel
func (r *Runner) streamOutput(reader io.Reader, outputChan chan<- OutputLine, isError bool) {
	scanner := bufio.NewScanner(reader)
	// Increase buffer size for potentially long JSON lines
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		now := time.Now()

		// Write to log file
		prefix := "OUT"
		if isError {
			prefix = "ERR"
		}
		r.writeToLog(fmt.Sprintf("[%s] %s: %s\n", now.Format("15:04:05"), prefix, line))

		// Send to channel
		outputChan <- OutputLine{
			Line:      line,
			Timestamp: now,
			IsError:   isError,
		}
	}
}

// writeToLog safely writes to the log file
func (r *Runner) writeToLog(s string) {
	if r.logWriter != nil {
		_, _ = r.logWriter.WriteString(s)
	}
}

// Stop gracefully stops the running command
func (r *Runner) Stop() {
	if r.cancelFunc != nil {
		r.cancelFunc()
	}
}

// Close closes the log file
func (r *Runner) Close() error {
	if r.logWriter != nil {
		return r.logWriter.Close()
	}
	return nil
}

// GetLogFile returns the path to the log file
func (r *Runner) GetLogFile() string {
	return r.LogFile
}

// IsRunning returns true if the runner is currently executing
func (r *Runner) IsRunning() bool {
	r.runningMu.RLock()
	defer r.runningMu.RUnlock()
	return r.running
}
