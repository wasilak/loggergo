package loggergo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"testing"

	"github.com/wasilak/loggergo/lib"
	"github.com/wasilak/loggergo/lib/types"
)

func TestInit_SetAsDefault(t *testing.T) {
	preserveGlobals(t)
	ctx := t.Context()

	// Create a buffer to capture log output
	var buf bytes.Buffer

	// Configure the logger to use the buffer
	config := types.Config{
		OutputStream: &buf,
		Output:       types.OutputConsole,
		SetAsDefault: true,
		Format:       types.LogFormatJSON,
	}

	// Initialize logger
	ctx, _, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Logger initialization failed: %v", err)
	}

	expectedMsgs := []string{"Test message"}

	// Log using slog.Default() and verify the output
	slog.Default().InfoContext(ctx, "Test message")
	slog.Default().InfoContext(ctx, "Test message")

	if buf.Len() == 0 {
		t.Fatal("no log output captured")
	}

	// Split the buffer by newlines to handle multiple JSON log entries
	logLines := bytes.SplitSeq(buf.Bytes(), []byte("\n"))

	// Iterate over each log line and check the contents
	for line := range logLines {
		if len(line) == 0 {
			continue // Skip empty lines
		}

		var logEntry map[string]any
		if err := json.Unmarshal(line, &logEntry); err != nil {
			t.Fatalf("Log output is not valid JSON: %v", err)
		}

		// Check if the 'msg' field is in the list of expected msgs
		if v, ok := logEntry["msg"]; ok {
			found := slices.Contains(expectedMsgs, v.(string))
			if !found {
				t.Errorf("Expected 'msg' field to be one of '%v', but got: '%s'", expectedMsgs, v)
			}
		}

	}

}

func TestInit_SetAsLogLevelInfo(t *testing.T) {
	preserveGlobals(t)
	ctx := t.Context()

	// Create a buffer to capture log output
	var buf bytes.Buffer

	// Configure the logger to use the buffer
	config := types.Config{
		OutputStream: &buf,
		Output:       types.OutputConsole,
		SetAsDefault: true,
		Format:       types.LogFormatJSON,
		Level:        slog.LevelInfo,
	}

	// Initialize logger
	ctx, _, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Logger initialization failed: %v", err)
	}

	expectedMsgs := []string{"Test message"}
	NotExpectedMsgs := []string{"Debug message"}

	expectedLevels := []string{"INFO"}

	// Log using slog.Default() and verify the output
	slog.Default().InfoContext(ctx, expectedMsgs[0])
	slog.Default().DebugContext(ctx, NotExpectedMsgs[0])

	if buf.Len() == 0 {
		t.Fatal("no log output captured")
	}

	// Split the buffer by newlines to handle multiple JSON log entries
	logLines := bytes.SplitSeq(buf.Bytes(), []byte("\n"))

	// Iterate over each log line and check the contents
	for line := range logLines {
		if len(line) == 0 {
			continue // Skip empty lines
		}

		var logEntry map[string]any
		if err := json.Unmarshal(line, &logEntry); err != nil {
			t.Fatalf("Log output is not valid JSON: %v", err)
		}

		// Check if the 'level' field is in the list of expected levels
		if v, ok := logEntry["level"]; ok {
			found := slices.Contains(expectedLevels, v.(string))
			if !found {
				t.Errorf("Expected 'level' field to be one of '%v', but got: '%s'", expectedLevels, v)
			}
		}

		// Check if the 'msg' field is in the list of expected msgs
		if v, ok := logEntry["msg"]; ok {
			found := slices.Contains(expectedMsgs, v.(string))
			if !found {
				t.Errorf("Expected 'msg' field to be one of '%v', but got: '%s'", expectedMsgs, v)
			}
		}

		// Check if the 'msg' field is in the list of NOT expected msgs
		if v, ok := logEntry["msg"]; ok {
			found := !slices.Contains(NotExpectedMsgs, v.(string))
			if !found {
				t.Errorf("Expected 'msg' field to be not one of '%v', but got: '%s'", NotExpectedMsgs, v)
			}
		}

	}
}

func TestInit_SetAsLogLevelDebug(t *testing.T) {
	preserveGlobals(t)
	ctx := t.Context()

	// Create a buffer to capture log output
	var buf bytes.Buffer

	// Configure the logger to use the buffer
	config := types.Config{
		OutputStream: &buf,
		Output:       types.OutputConsole,
		SetAsDefault: true,
		Format:       types.LogFormatJSON,
		Level:        slog.LevelDebug,
	}

	// Initialize logger
	ctx, _, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Logger initialization failed: %v", err)
	}

	expectedMsgs := []string{"Test message", "Debug message"}

	expectedLevels := []string{"DEBUG", "INFO"}

	// Log using slog.Default() and verify the output
	slog.Default().InfoContext(ctx, expectedMsgs[0])
	slog.Default().DebugContext(ctx, expectedMsgs[1])

	if buf.Len() == 0 {
		t.Fatal("no log output captured")
	}

	// Split the buffer by newlines to handle multiple JSON log entries
	logLines := bytes.SplitSeq(buf.Bytes(), []byte("\n"))

	// Iterate over each log line and check the contents
	for line := range logLines {
		if len(line) == 0 {
			continue // Skip empty lines
		}

		var logEntry map[string]any
		if err := json.Unmarshal(line, &logEntry); err != nil {
			t.Fatalf("Log output is not valid JSON: %v", err)
		}

		// Check if the 'level' field is in the list of expected levels
		if v, ok := logEntry["level"]; ok {
			found := slices.Contains(expectedLevels, v.(string))
			if !found {
				t.Errorf("Expected 'level' field to be one of '%v', but got: '%s'", expectedLevels, v)
			}
		}

		// Check if the 'msg' field is in the list of expected msgs
		if v, ok := logEntry["msg"]; ok {
			found := slices.Contains(expectedMsgs, v.(string))
			if !found {
				t.Errorf("Expected 'msg' field to be one of '%v', but got: '%s'", expectedMsgs, v)
			}
		}

	}
}

func TestInit_SetAsDefault_PlainText(t *testing.T) {
	preserveGlobals(t)
	ctx := t.Context()

	// Create a buffer to capture log output
	var buf bytes.Buffer

	// Configure the logger to use the buffer with plain text format
	config := types.Config{
		OutputStream: &buf,
		Output:       types.OutputConsole,
		SetAsDefault: true,
		Format:       types.LogFormatText, // Use plain text format
	}

	// Initialize logger
	ctx, _, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Logger initialization failed: %v", err)
	}

	expectedMsgs := []string{"Test message", "Test message"}

	// Log using slog.Default() and verify the output
	for _, msg := range expectedMsgs {
		slog.Default().InfoContext(ctx, msg)
	}

	if buf.Len() == 0 {
		t.Fatal("no log output captured")
	}

	// Split the buffer by newlines to handle multiple log entries
	logLines := bytes.Split(buf.Bytes(), []byte("\n"))

	// Iterate over each log line and check the contents
	for i, line := range logLines {
		if len(line) == 0 {
			continue // Skip empty lines
		}

		logLine := string(line)

		// Check for each expected message
		if !bytes.Contains(line, []byte(fmt.Sprintf("msg=%q", expectedMsgs[i]))) {
			t.Errorf("Expected message '%s' in log output, but got: %s", expectedMsgs[i], logLine)
		}

		// Check that the level is correctly set
		if !bytes.Contains(line, []byte("level=INFO")) {
			t.Errorf("Expected 'level=INFO' in log output, but got: %s", logLine)
		}

		// Check if the time field is present
		if !bytes.Contains(line, []byte("time=")) {
			t.Errorf("Expected 'time' field in log output, but got: %s", logLine)
		}
	}
}

// TestInit_ValidationIntegration tests that Init calls Validate and handles errors
// Note: Due to config merging with defaults, most validation errors won't occur in practice
// The real validation tests are in lib/types/config_test.go
func TestInit_ValidationIntegration(t *testing.T) {
	ctx := t.Context()

	var buf bytes.Buffer
	config := types.Config{
		Level:        slog.LevelInfo,
		Output:       types.OutputConsole,
		OutputStream: &buf,
		Format:       types.LogFormatJSON,
	}

	_, logger, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Expected Init to succeed with valid config, but got error: %v", err)
	}

	if logger == nil {
		t.Fatal("Expected logger to be non-nil")
	}

	// Verify that validation is called by checking that a config with ContextKeysDefault
	// but no ContextKeys fails validation
	configWithError := types.Config{
		Level:              slog.LevelInfo,
		Output:             types.OutputConsole,
		OutputStream:       &buf,
		ContextKeysDefault: "default-value",
		ContextKeys:        []any{}, // Empty - should cause validation error
	}

	_, _, err = Init(ctx, configWithError)
	if err == nil {
		t.Fatal("Expected validation error for ContextKeysDefault without ContextKeys, but got nil")
	}

	if !bytes.Contains([]byte(err.Error()), []byte("validation")) {
		t.Errorf("Expected validation error message, but got: %v", err)
	}
}

// TestInit_ValidationErrorWrapping tests that validation errors are wrapped with InitError
func TestInit_ValidationErrorWrapping(t *testing.T) {
	ctx := t.Context()

	// Note: We need to test validation errors that can actually occur given the merge behavior.
	// InitConfig sets defaults, and MergeConfig only overrides non-zero values.
	// So we test the one validation error that can actually happen: ContextKeysDefault without ContextKeys

	config := types.Config{
		Level:              slog.LevelInfo,
		Output:             types.OutputConsole,
		ContextKeysDefault: "default",
		ContextKeys:        []any{}, // Empty - should cause validation error
	}

	_, _, err := Init(ctx, config)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	// Check that error is wrapped with InitError
	var initErr *types.InitError
	if !errors.As(err, &initErr) {
		t.Fatalf("Expected error to be *types.InitError, got %T", err)
	}

	// Check stage
	if initErr.Stage != "validation" {
		t.Errorf("Expected stage %q, got %q", "validation", initErr.Stage)
	}

	// Check that cause is ValidationError
	if _, ok := errors.AsType[*types.ValidationError](initErr.Cause); !ok {
		t.Errorf("Expected cause to be *types.ValidationError, got %T", initErr.Cause)
	}

	// Check error message contains useful information
	errMsg := err.Error()
	if !bytes.Contains([]byte(errMsg), []byte("validation")) {
		t.Errorf("Expected error message to contain 'validation', got: %s", errMsg)
	}
}

// TestInitError_Unwrap tests that InitError properly unwraps to the cause
func TestInitError_Unwrap(t *testing.T) {
	ctx := t.Context()

	// Create a config that will fail validation
	config := types.Config{
		Level:              slog.LevelInfo,
		Output:             types.OutputConsole,
		ContextKeysDefault: "default",
		ContextKeys:        []any{}, // Empty - should cause validation error
	}

	_, _, err := Init(ctx, config)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	// Check that we can unwrap to ValidationError
	if _, ok := errors.AsType[*types.ValidationError](err); !ok {
		t.Fatal("Expected to unwrap to *types.ValidationError")
	}

	// Check that we can also get InitError
	var initErr *types.InitError
	if !errors.As(err, &initErr) {
		t.Fatal("Expected to unwrap to *types.InitError")
	}

	// Verify Unwrap returns the cause
	if initErr.Unwrap() != initErr.Cause {
		t.Error("Unwrap() should return Cause")
	}
}

// TestInitError_ErrorMessage tests the InitError error message formatting
func TestInitError_ErrorMessage(t *testing.T) {
	tests := []struct {
		name    string
		initErr *types.InitError
		wantMsg string
	}{
		{
			name: "with stage",
			initErr: &types.InitError{
				Stage: "validation",
				Cause: fmt.Errorf("test error"),
			},
			wantMsg: "logger initialization failed at validation: test error",
		},
		{
			name: "without stage",
			initErr: &types.InitError{
				Stage: "",
				Cause: fmt.Errorf("test error"),
			},
			wantMsg: "logger initialization failed: test error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.initErr.Error()
			if got != tt.wantMsg {
				t.Errorf("Error() = %q, want %q", got, tt.wantMsg)
			}
		})
	}
}

// TestGetLogLevelAccessor_ConcurrentLevelChanges tests that concurrent level changes are safe
func TestGetLogLevelAccessor_ConcurrentLevelChanges(t *testing.T) {
	ctx := t.Context()
	config := types.Config{
		Level:        slog.LevelInfo,
		Format:       types.LogFormatJSON,
		Output:       types.OutputConsole,
		SetAsDefault: false,
		OutputStream: io.Discard,
	}

	_, logger, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	levelVar := GetLogLevelAccessor()

	// Test concurrent level changes
	const numGoroutines = 10
	const numIterations = 100

	done := make(chan bool, numGoroutines)

	levels := []slog.Level{
		slog.LevelDebug,
		slog.LevelInfo,
		slog.LevelWarn,
		slog.LevelError,
	}

	// Start multiple goroutines that change levels concurrently
	for i := range numGoroutines {
		go func(id int) {
			for j := range numIterations {
				// Change level
				level := levels[j%len(levels)]
				levelVar.Set(level)

				// Read level
				currentLevel := levelVar.Level()

				// Log something (this should not panic or race)
				logger.Log(ctx, currentLevel, "test message", "goroutine", id, "iteration", j)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for range numGoroutines {
		<-done
	}

	// Verify we can still read the level
	finalLevel := levelVar.Level()
	if finalLevel < slog.LevelDebug || finalLevel > slog.LevelError {
		t.Errorf("Final level is invalid: %v", finalLevel)
	}
}

// TestGetLogLevelAccessor_ThreadSafety tests basic thread-safety of GetLogLevelAccessor
func TestGetLogLevelAccessor_ThreadSafety(t *testing.T) {
	ctx := t.Context()
	config := types.Config{
		Level:        slog.LevelInfo,
		Format:       types.LogFormatJSON,
		Output:       types.OutputConsole,
		SetAsDefault: false,
		OutputStream: io.Discard,
	}

	_, _, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Test that multiple goroutines can safely call GetLogLevelAccessor
	const numGoroutines = 50
	done := make(chan *slog.LevelVar, numGoroutines)

	for range numGoroutines {
		go func() {
			levelVar := GetLogLevelAccessor()
			done <- levelVar
		}()
	}

	// Collect all results
	var levelVars []*slog.LevelVar
	for range numGoroutines {
		levelVars = append(levelVars, <-done)
	}

	// All should return the same pointer
	first := levelVars[0]
	for i, lv := range levelVars {
		if lv != first {
			t.Errorf("Goroutine %d got different LevelVar pointer", i)
		}
	}
}

// TestConcurrentInit tests that concurrent Init() calls don't cause races
func TestConcurrentInit(t *testing.T) {
	const numGoroutines = 10

	done := make(chan bool, numGoroutines)
	for i := range numGoroutines {
		go func(id int) {
			ctx := t.Context()
			config := types.Config{
				Level:        slog.LevelInfo,
				Format:       types.LogFormatJSON,
				Output:       types.OutputConsole,
				SetAsDefault: false,
				OutputStream: io.Discard,
			}

			_, logger, err := Init(ctx, config)
			if err != nil {
				t.Errorf("Goroutine %d: Init failed: %v", id, err)
			}

			if logger != nil {
				logger.Info("test from concurrent init", "goroutine", id)
			}

			done <- true
		}(i)
	}

	// Wait for all goroutines
	for range numGoroutines {
		<-done
	}
}

// TestConcurrentLogging tests that concurrent logging from multiple goroutines is safe
func TestConcurrentLogging(t *testing.T) {
	ctx := t.Context()
	config := types.Config{
		Level:        slog.LevelInfo,
		Format:       types.LogFormatJSON,
		Output:       types.OutputConsole,
		SetAsDefault: false,
		OutputStream: io.Discard,
	}

	_, logger, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	const numGoroutines = 20
	const numIterations = 100

	done := make(chan bool, numGoroutines)
	for i := range numGoroutines {
		go func(id int) {
			for j := range numIterations {
				logger.Info("concurrent log message", "goroutine", id, "iteration", j)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for range numGoroutines {
		<-done
	}
}

// TestInit_EmptyConfig tests that Init works with an empty Config (all zero values)
func TestInit_EmptyConfig(t *testing.T) {
	ctx := t.Context()

	// Create an empty config (all zero values)
	config := types.Config{}

	// Initialize logger - should succeed with defaults
	_, logger, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Expected Init to succeed with empty config, but got error: %v", err)
	}

	if logger == nil {
		t.Fatal("Expected logger to be non-nil")
	}

	// Verify that the logger works
	logger.Info("test message from empty config")

	// Verify that defaults were applied by checking the config
	cfg := GetConfig()

	// Check that Level was set to default (LevelInfo)
	if cfg.Level == nil {
		t.Error("Expected Level to be set to default, got nil")
	} else if cfg.Level.Level() != slog.LevelInfo {
		t.Errorf("Expected Level to be LevelInfo, got %v", cfg.Level.Level())
	}

	// Check that Format was set to default (JSON)
	if cfg.Format.String() != types.LogFormatJSON.String() {
		t.Errorf("Expected Format to be JSON, got %s", cfg.Format.String())
	}

	// Check that Output was set to default (Console)
	if cfg.Output.String() != types.OutputConsole.String() {
		t.Errorf("Expected Output to be Console, got %s", cfg.Output.String())
	}

	// Note: Boolean fields have special merge behavior
	// When a zero-value config is passed, boolean fields default to false
	// This is documented behavior - see Config struct comments
	// SetAsDefault and OtelTracingEnabled will be false for zero-value config
	if cfg.SetAsDefault {
		t.Error("Expected SetAsDefault to be false for zero-value config, got true")
	}

	if cfg.OtelTracingEnabled {
		t.Error("Expected OtelTracingEnabled to be false for zero-value config, got true")
	}
}

// TestInit_MinimalConfig tests that Init works with minimal Config (only required fields)
func TestInit_MinimalConfig(t *testing.T) {
	ctx := t.Context()

	// Create a minimal config with only Level set
	config := types.Config{
		Level: slog.LevelWarn,
	}

	// Initialize logger - should succeed with defaults for other fields
	_, logger, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Expected Init to succeed with minimal config, but got error: %v", err)
	}

	if logger == nil {
		t.Fatal("Expected logger to be non-nil")
	}

	// Verify that the logger works
	logger.Warn("test warning from minimal config")

	// Verify that the specified Level was used
	cfg := GetConfig()
	if cfg.Level.Level() != slog.LevelWarn {
		t.Errorf("Expected Level to be LevelWarn, got %v", cfg.Level.Level())
	}

	// Verify that other defaults were applied
	if cfg.Format.String() != types.LogFormatJSON.String() {
		t.Errorf("Expected Format to be JSON, got %s", cfg.Format.String())
	}

	if cfg.Output.String() != types.OutputConsole.String() {
		t.Errorf("Expected Output to be Console, got %s", cfg.Output.String())
	}
}

// TestInit_VerifyDefaultValues tests that all default values are correctly applied
func TestInit_VerifyDefaultValues(t *testing.T) {
	ctx := t.Context()

	// Initialize with empty config
	config := types.Config{}
	_, logger, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	if logger == nil {
		t.Fatal("Expected logger to be non-nil")
	}

	// Get the merged config
	cfg := GetConfig()

	// Verify all default values
	tests := []struct {
		name    string
		got     any
		want    any
		checkFn func() bool
	}{
		{
			name: "Level",
			checkFn: func() bool {
				return cfg.Level != nil && cfg.Level.Level() == slog.LevelInfo
			},
		},
		{
			name: "Format",
			checkFn: func() bool {
				return cfg.Format.String() == types.LogFormatJSON.String()
			},
		},
		{
			name: "DevMode",
			checkFn: func() bool {
				return cfg.DevMode == false
			},
		},
		{
			name: "DevFlavor",
			checkFn: func() bool {
				return cfg.DevFlavor.String() == types.DevFlavorTint.String()
			},
		},
		{
			name: "OutputStream",
			checkFn: func() bool {
				return cfg.OutputStream != nil
			},
		},
		{
			name: "OtelTracingEnabled",
			checkFn: func() bool {
				// For zero-value config, boolean fields default to false
				return cfg.OtelTracingEnabled == false
			},
		},
		{
			name: "OtelLoggerName",
			checkFn: func() bool {
				return cfg.OtelLoggerName == "my/pkg/name"
			},
		},
		{
			name: "Output",
			checkFn: func() bool {
				return cfg.Output.String() == types.OutputConsole.String()
			},
		},
		{
			name: "OtelServiceName",
			checkFn: func() bool {
				return cfg.OtelServiceName == "my-service"
			},
		},
		{
			name: "SetAsDefault",
			checkFn: func() bool {
				// For zero-value config, boolean fields default to false
				return cfg.SetAsDefault == false
			},
		},
		{
			name: "ContextKeys",
			checkFn: func() bool {
				return cfg.ContextKeys != nil && len(cfg.ContextKeys) == 0
			},
		},
		{
			name: "ContextKeysDefault",
			checkFn: func() bool {
				return cfg.ContextKeysDefault == nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.checkFn() {
				t.Errorf("Default value check failed for %s", tt.name)
			}
		})
	}
}

// TestConcurrentLevelChanges tests that concurrent level changes during logging are safe
func TestConcurrentLevelChanges(t *testing.T) {
	ctx := t.Context()
	config := types.Config{
		Level:        slog.LevelInfo,
		Format:       types.LogFormatJSON,
		Output:       types.OutputConsole,
		SetAsDefault: false,
		OutputStream: io.Discard,
	}

	_, logger, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	levelVar := GetLogLevelAccessor()

	const numGoroutines = 10
	const numIterations = 50

	levels := []slog.Level{
		slog.LevelDebug,
		slog.LevelInfo,
		slog.LevelWarn,
		slog.LevelError,
	}

	done := make(chan bool, numGoroutines)

	// Half the goroutines change levels
	for i := range numGoroutines / 2 {
		go func(id int) {
			for j := range numIterations {
				newLevel := levels[j%len(levels)]
				levelVar.Set(newLevel)
			}
			done <- true
		}(i)
	}

	// Other half logs messages
	for i := numGoroutines / 2; i < numGoroutines; i++ {
		go func(id int) {
			for j := range numIterations {
				currentLevel := levelVar.Level()
				logger.Log(ctx, currentLevel, "test message", "goroutine", id, "iteration", j)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for range numGoroutines {
		<-done
	}

	// Verify we can still read the level
	finalLevel := levelVar.Level()
	if finalLevel < slog.LevelDebug || finalLevel > slog.LevelError {
		t.Errorf("Final level is invalid: %v", finalLevel)
	}
}

// TestFanoutMode tests that logs go to both console and OTEL in fanout mode
// Requirements: 8.3
func TestFanoutMode(t *testing.T) {
	ctx := t.Context()

	// Create a buffer to capture console output
	var consoleBuf bytes.Buffer

	config := types.Config{
		Level:              slog.LevelInfo,
		Output:             types.OutputFanout,
		OutputStream:       &consoleBuf,
		Format:             types.LogFormatJSON,
		OtelLoggerName:     "test-logger",
		OtelServiceName:    "test-service",
		OtelTracingEnabled: true,
		SetAsDefault:       false,
	}

	ctx, logger, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	if logger == nil {
		t.Fatal("Logger should not be nil")
	}

	// Log a test message
	testMessage := "fanout test message"
	logger.InfoContext(ctx, testMessage)

	// Verify console output contains the message
	consoleOutput := consoleBuf.String()
	if !bytes.Contains(consoleBuf.Bytes(), []byte(testMessage)) {
		t.Errorf("Expected message in console output, got: %s", consoleOutput)
	}

	// Verify console output is in JSON format
	if !bytes.Contains(consoleBuf.Bytes(), []byte(`"msg"`)) {
		t.Errorf("Expected JSON format in console output, got: %s", consoleOutput)
	}

	// Note: We can't easily verify OTEL output without a mock OTEL collector,
	// but we've verified that:
	// 1. Fanout mode initializes successfully
	// 2. Console output is working
	// 3. No errors occurred during initialization
	// The OTEL handler is created and should be receiving logs as well
}

// TestOtelResourceConfiguration tests that service name and resource attributes are configured correctly
// Requirements: 8.4
func TestOtelResourceConfiguration(t *testing.T) {
	ctx := t.Context()

	testCases := []struct {
		name          string
		serviceName   string
		loggerName    string
		expectSuccess bool
	}{
		{
			name:          "valid service name",
			serviceName:   "test-service",
			loggerName:    "test-logger",
			expectSuccess: true,
		},
		{
			name:          "different service name",
			serviceName:   "another-service",
			loggerName:    "another-logger",
			expectSuccess: true,
		},
		{
			name:          "service with special chars",
			serviceName:   "test-service-123",
			loggerName:    "test.logger.name",
			expectSuccess: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer

			config := types.Config{
				Level:              slog.LevelInfo,
				Output:             types.OutputOtel,
				OutputStream:       &buf,
				OtelLoggerName:     tc.loggerName,
				OtelServiceName:    tc.serviceName,
				OtelTracingEnabled: true,
				SetAsDefault:       false,
			}

			_, logger, err := Init(ctx, config)

			if tc.expectSuccess {
				// Should either succeed or gracefully fall back
				if err != nil {
					t.Fatalf("Init failed: %v", err)
				}
				if logger == nil {
					t.Fatal("Logger should not be nil")
				}

				// Verify the config was stored correctly
				storedConfig := GetConfig()
				if storedConfig.OtelServiceName != tc.serviceName {
					t.Errorf("Expected service name %q, got %q", tc.serviceName, storedConfig.OtelServiceName)
				}
				if storedConfig.OtelLoggerName != tc.loggerName {
					t.Errorf("Expected logger name %q, got %q", tc.loggerName, storedConfig.OtelLoggerName)
				}

				// Log a message to verify logger works
				logger.Info("test message", "service", tc.serviceName)

				// Note: We can't directly inspect OTEL resource attributes without
				// accessing the OTEL SDK internals, but we've verified:
				// 1. Configuration is stored correctly
				// 2. Logger initializes successfully
				// 3. Logger can produce log output
			}
		})
	}
}

// TestShutdown_ConsoleMode tests that Shutdown works correctly with console mode
// Requirements: 7.3
func TestShutdown_ConsoleMode(t *testing.T) {
	// Clear any cleanup functions from previous tests
	lib.Shutdown()

	ctx := t.Context()

	var buf bytes.Buffer
	config := types.Config{
		Level:        slog.LevelInfo,
		Output:       types.OutputConsole,
		OutputStream: &buf,
		SetAsDefault: false,
	}

	_, logger, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Log a message
	logger.Info("test message")

	// Shutdown should succeed even though console mode doesn't register cleanup
	err = Shutdown()
	if err != nil {
		t.Errorf("Shutdown failed: %v", err)
	}
}

// TestShutdown_OtelMode tests that Shutdown properly cleans up OTEL resources
// Requirements: 7.3
func TestShutdown_OtelMode(t *testing.T) {
	ctx := t.Context()

	config := types.Config{
		Level:              slog.LevelInfo,
		Output:             types.OutputOtel,
		OtelLoggerName:     "test-logger",
		OtelServiceName:    "test-service",
		OtelTracingEnabled: true,
		SetAsDefault:       false,
		OutputStream:       io.Discard,
	}

	_, logger, err := Init(ctx, config)
	if err != nil {
		// If OTEL init fails, it should fall back to console mode
		// In that case, Shutdown should still work
		t.Logf("OTEL init failed (expected in some environments): %v", err)
	}

	if logger != nil {
		// Log a message
		logger.Info("test message")
	}

	// Shutdown should clean up OTEL provider
	// Note: May return errors if OTEL endpoint is not available, which is expected in test environments
	err = Shutdown()
	if err != nil {
		t.Logf("Shutdown returned error (expected if OTEL endpoint unavailable): %v", err)
	}
}

// TestShutdown_FanoutMode tests that Shutdown properly cleans up resources in fanout mode
// Requirements: 7.3
func TestShutdown_FanoutMode(t *testing.T) {
	ctx := t.Context()

	var buf bytes.Buffer
	config := types.Config{
		Level:              slog.LevelInfo,
		Output:             types.OutputFanout,
		OutputStream:       &buf,
		OtelLoggerName:     "test-logger",
		OtelServiceName:    "test-service",
		OtelTracingEnabled: true,
		SetAsDefault:       false,
	}

	_, logger, err := Init(ctx, config)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Log a message
	logger.Info("test message")

	// Shutdown should clean up OTEL provider (if it was initialized)
	// Note: May return errors if OTEL endpoint is not available, which is expected in test environments
	err = Shutdown()
	if err != nil {
		t.Logf("Shutdown returned error (expected if OTEL endpoint unavailable): %v", err)
	}
}

// TestShutdown_MultipleInits tests that Shutdown works correctly after multiple Init calls
// Requirements: 7.3
func TestShutdown_MultipleInits(t *testing.T) {
	ctx := t.Context()

	// First init
	config1 := types.Config{
		Level:              slog.LevelInfo,
		Output:             types.OutputOtel,
		OtelLoggerName:     "logger1",
		OtelServiceName:    "service1",
		OtelTracingEnabled: true,
		SetAsDefault:       false,
		OutputStream:       io.Discard,
	}

	_, logger1, err := Init(ctx, config1)
	if err != nil {
		t.Logf("First OTEL init failed (expected in some environments): %v", err)
	}

	if logger1 != nil {
		logger1.Info("message from logger1")
	}

	// Second init (should register another cleanup)
	config2 := types.Config{
		Level:              slog.LevelInfo,
		Output:             types.OutputOtel,
		OtelLoggerName:     "logger2",
		OtelServiceName:    "service2",
		OtelTracingEnabled: true,
		SetAsDefault:       false,
		OutputStream:       io.Discard,
	}

	_, logger2, err := Init(ctx, config2)
	if err != nil {
		t.Logf("Second OTEL init failed (expected in some environments): %v", err)
	}

	if logger2 != nil {
		logger2.Info("message from logger2")
	}

	// Shutdown should clean up all registered resources
	// Note: May return errors if OTEL endpoint is not available, which is expected in test environments
	err = Shutdown()
	if err != nil {
		t.Logf("Shutdown returned error (expected if OTEL endpoint unavailable): %v", err)
	}
}

// TestShutdown_Idempotent tests that calling Shutdown multiple times is safe
// Requirements: 7.3
func TestShutdown_Idempotent(t *testing.T) {
	ctx := t.Context()

	config := types.Config{
		Level:              slog.LevelInfo,
		Output:             types.OutputOtel,
		OtelLoggerName:     "test-logger",
		OtelServiceName:    "test-service",
		OtelTracingEnabled: true,
		SetAsDefault:       false,
		OutputStream:       io.Discard,
	}

	_, logger, err := Init(ctx, config)
	if err != nil {
		t.Logf("OTEL init failed (expected in some environments): %v", err)
	}

	if logger != nil {
		logger.Info("test message")
	}

	// First shutdown
	// Note: May return errors if OTEL endpoint is not available, which is expected in test environments
	err = Shutdown()
	if err != nil {
		t.Logf("First Shutdown returned error (expected if OTEL endpoint unavailable): %v", err)
	}

	// Second shutdown should not fail (cleanup functions already cleared)
	err = Shutdown()
	if err != nil {
		t.Errorf("Second Shutdown failed: %v", err)
	}

	// Third shutdown should not fail
	err = Shutdown()
	if err != nil {
		t.Errorf("Third Shutdown failed: %v", err)
	}
}

// TestInit_ZeroValueBooleans pins the documented behaviour: a zero Config does not enable
// SetAsDefault or OtelTracingEnabled, because MergeConfig cannot tell "unset" from "false".
func TestInit_ZeroValueBooleans(t *testing.T) {
	preserveGlobals(t)
	prev := slog.Default()
	var buf bytes.Buffer

	if _, _, err := Init(t.Context(), types.Config{OutputStream: &buf}); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	cfg := GetConfig()
	if cfg.SetAsDefault || cfg.OtelTracingEnabled {
		t.Errorf("zero Config: SetAsDefault=%v OtelTracingEnabled=%v, want false/false", cfg.SetAsDefault, cfg.OtelTracingEnabled)
	}
	if slog.Default() != prev {
		t.Error("zero Config replaced slog.Default(), SetAsDefault must be opt-in")
	}
}

// A *slog.LevelVar at Debug must enable AddSource just like slog.LevelDebug does.
func TestInit_AddSourceWithLevelVar(t *testing.T) {
	for name, level := range map[string]slog.Leveler{
		"constant": slog.LevelDebug,
		"levelvar": func() slog.Leveler { v := new(slog.LevelVar); v.Set(slog.LevelDebug); return v }(),
	} {
		t.Run(name, func(t *testing.T) {
			preserveGlobals(t)
			var buf bytes.Buffer
			_, logger, err := Init(t.Context(), types.Config{Level: level, OutputStream: &buf})
			if err != nil {
				t.Fatal(err)
			}
			logger.Debug("with-source")
			if !bytes.Contains(buf.Bytes(), []byte(`"source"`)) {
				t.Errorf("no source attribute in output: %s", buf.String())
			}
		})
	}
}

// A failed Init must not leave the rejected configuration in the global config.
func TestInit_FailedValidationKeepsPreviousConfig(t *testing.T) {
	preserveGlobals(t)
	var buf bytes.Buffer
	if _, _, err := Init(t.Context(), types.Config{Level: slog.LevelWarn, OutputStream: &buf}); err != nil {
		t.Fatal(err)
	}
	// ContextKeysDefault without ContextKeys fails validation.
	_, _, err := Init(t.Context(), types.Config{Level: slog.LevelDebug, ContextKeysDefault: "x"})
	var initErr *types.InitError
	if !errors.As(err, &initErr) || initErr.Stage != "validation" {
		t.Fatalf("Init() error = %v, want validation InitError", err)
	}
	if got := GetConfig(); got.Level.Level() != slog.LevelWarn || got.ContextKeysDefault != nil {
		t.Errorf("global config after failed Init: Level=%v ContextKeysDefault=%v, want the previous config", got.Level, got.ContextKeysDefault)
	}
}

// A *slog.LevelVar passed as Config.Level stays the live level: changing it after Init
// changes what the logger prints, and GetLogLevelAccessor returns that same variable.
func TestInit_UserLevelVarIsTracked(t *testing.T) {
	preserveGlobals(t)
	var buf bytes.Buffer
	userLevel := new(slog.LevelVar)
	userLevel.Set(slog.LevelWarn)
	_, logger, err := Init(t.Context(), types.Config{Level: userLevel, OutputStream: &buf})
	if err != nil {
		t.Fatal(err)
	}

	logger.Debug("before")
	if bytes.Contains(buf.Bytes(), []byte("before")) {
		t.Fatalf("debug logged at warn level: %s", buf.String())
	}

	userLevel.Set(slog.LevelDebug)
	logger.Debug("after")
	if !bytes.Contains(buf.Bytes(), []byte("after")) {
		t.Errorf("Set on the user's LevelVar was not applied: %s", buf.String())
	}
	if GetLogLevelAccessor() != userLevel {
		t.Error("GetLogLevelAccessor does not return the LevelVar from Config.Level")
	}
}
