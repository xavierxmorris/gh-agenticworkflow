//go:build !integration

package logger

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"
)

// newEnabledLogger creates a Logger with enabled=true for testing, bypassing DEBUG env.
func newEnabledLogger(namespace string) *Logger {
	return &Logger{
		namespace: namespace,
		enabled:   true,
		lastLog:   time.Now(),
	}
}

// newDisabledLogger creates a Logger with enabled=false for testing.
func newDisabledLogger(namespace string) *Logger {
	return &Logger{
		namespace: namespace,
		enabled:   false,
		lastLog:   time.Now(),
	}
}

func TestFormatSlogValue(t *testing.T) {
	t.Run("slog.Value input returns its string representation", func(t *testing.T) {
		val := slog.StringValue("hello")
		result := formatSlogValue(val)
		if result != "hello" {
			t.Errorf("formatSlogValue(slog.StringValue) = %q, want %q", result, "hello")
		}
	})

	t.Run("non-slog.Value input uses AnyValue conversion", func(t *testing.T) {
		// Passing a plain string (not a slog.Value) exercises the fallback path
		result := formatSlogValue("plain string")
		if result == "" {
			t.Error("formatSlogValue with plain string should return non-empty result")
		}
	})
}

func TestNewSlogHandler(t *testing.T) {
	l := newEnabledLogger("test:slog")
	handler := NewSlogHandler(l)
	if handler == nil {
		t.Fatal("NewSlogHandler returned nil")
	}
	if handler.logger != l {
		t.Error("NewSlogHandler should store the provided logger")
	}
}

func TestSlogHandlerEnabled(t *testing.T) {
	t.Run("enabled logger reports enabled", func(t *testing.T) {
		l := newEnabledLogger("test:slog")
		handler := NewSlogHandler(l)
		if !handler.Enabled(context.Background(), slog.LevelInfo) {
			t.Error("SlogHandler.Enabled() should return true when logger is enabled")
		}
	})

	t.Run("disabled logger reports disabled", func(t *testing.T) {
		l := newDisabledLogger("test:slog")
		handler := NewSlogHandler(l)
		if handler.Enabled(context.Background(), slog.LevelInfo) {
			t.Error("SlogHandler.Enabled() should return false when logger is disabled")
		}
	})
}

func TestSlogHandlerHandle(t *testing.T) {
	tests := []struct {
		name           string
		level          slog.Level
		message        string
		attrs          []slog.Attr
		expectedPrefix string
		expectOutput   bool
	}{
		{
			name:           "debug level message",
			level:          slog.LevelDebug,
			message:        "debug message",
			expectedPrefix: "[DEBUG] debug message",
			expectOutput:   true,
		},
		{
			name:           "info level message",
			level:          slog.LevelInfo,
			message:        "info message",
			expectedPrefix: "[INFO] info message",
			expectOutput:   true,
		},
		{
			name:           "warn level message",
			level:          slog.LevelWarn,
			message:        "warn message",
			expectedPrefix: "[WARN] warn message",
			expectOutput:   true,
		},
		{
			name:           "error level message",
			level:          slog.LevelError,
			message:        "error message",
			expectedPrefix: "[ERROR] error message",
			expectOutput:   true,
		},
		{
			name:    "message with attributes",
			level:   slog.LevelInfo,
			message: "msg with attrs",
			attrs: []slog.Attr{
				slog.String("key", "value"),
				slog.Int("count", 42),
			},
			expectedPrefix: "[INFO] msg with attrs",
			expectOutput:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newEnabledLogger("test:slog")

			// Capture stderr
			oldStderr := os.Stderr
			r, w, _ := os.Pipe()
			os.Stderr = w

			handler := NewSlogHandler(l)

			record := slog.NewRecord(time.Now(), tt.level, tt.message, 0)
			for _, attr := range tt.attrs {
				record.AddAttrs(attr)
			}
			err := handler.Handle(context.Background(), record)

			w.Close()
			os.Stderr = oldStderr

			var buf bytes.Buffer
			io.Copy(&buf, r)
			output := buf.String()

			if err != nil {
				t.Errorf("Handle returned unexpected error: %v", err)
			}

			if tt.expectOutput && !strings.Contains(output, tt.expectedPrefix) {
				t.Errorf("Handle output %q should contain %q", output, tt.expectedPrefix)
			}
		})
	}
}

func TestSlogHandlerHandleDisabled(t *testing.T) {
	l := newDisabledLogger("test:slog")
	handler := NewSlogHandler(l)

	record := slog.NewRecord(time.Now(), slog.LevelInfo, "should not appear", 0)
	err := handler.Handle(context.Background(), record)
	if err != nil {
		t.Errorf("Handle returned unexpected error: %v", err)
	}
}

func TestSlogHandlerWithAttrs(t *testing.T) {
	l := newEnabledLogger("test:slog")
	handler := NewSlogHandler(l)
	attrs := []slog.Attr{slog.String("key", "value")}
	result := handler.WithAttrs(attrs)
	if result != handler {
		t.Error("WithAttrs should return the same handler instance")
	}
}

func TestSlogHandlerWithGroup(t *testing.T) {
	l := newEnabledLogger("test:slog")
	handler := NewSlogHandler(l)
	result := handler.WithGroup("mygroup")
	if result != handler {
		t.Error("WithGroup should return the same handler instance")
	}
}

func TestNewSlogLoggerWithHandler(t *testing.T) {
	l := newEnabledLogger("test:handler")
	slogLogger := NewSlogLoggerWithHandler(l)
	if slogLogger == nil {
		t.Fatal("NewSlogLoggerWithHandler returned nil")
	}

	// Capture stderr output
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	slogLogger.Info("test message from handler")

	w.Close()
	os.Stderr = oldStderr

	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	if !strings.Contains(output, "[INFO] test message from handler") {
		t.Errorf("Expected '[INFO] test message from handler' in output, got: %s", output)
	}
}

func TestSlogHandlerHandleWithAttrFormatting(t *testing.T) {
	l := newEnabledLogger("test:slog")

	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	handler := NewSlogHandler(l)

	record := slog.NewRecord(time.Now(), slog.LevelInfo, "test", 0)
	record.AddAttrs(
		slog.String("host", "example.com"),
		slog.Int("port", 8080),
	)
	_ = handler.Handle(context.Background(), record)

	w.Close()
	os.Stderr = oldStderr

	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	if !strings.Contains(output, "host=example.com") {
		t.Errorf("Expected 'host=example.com' in output, got: %s", output)
	}
	if !strings.Contains(output, "port=8080") {
		t.Errorf("Expected 'port=8080' in output, got: %s", output)
	}
}
