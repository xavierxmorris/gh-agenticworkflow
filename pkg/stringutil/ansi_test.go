//go:build !integration

package stringutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStripANSI(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "plain text no escape codes",
			input:    "hello world",
			expected: "hello world",
		},
		{
			name:     "basic color reset sequence",
			input:    "\x1b[0mhello\x1b[0m",
			expected: "hello",
		},
		{
			name:     "red color applied to text",
			input:    "\x1b[31mred text\x1b[0m",
			expected: "red text",
		},
		{
			name:     "bold green text",
			input:    "\x1b[1;32mbold green\x1b[0m",
			expected: "bold green",
		},
		{
			name:     "cursor movement CSI sequence",
			input:    "\x1b[2Atext",
			expected: "text",
		},
		{
			name:     "OSC sequence with BEL terminator",
			input:    "\x1b]0;window title\x07visible text",
			expected: "visible text",
		},
		{
			name:     "OSC sequence with ST terminator",
			input:    "\x1b]0;window title\x1b\\visible text",
			expected: "visible text",
		},
		{
			name:     "G0 character set selection",
			input:    "\x1b(Btext",
			expected: "text",
		},
		{
			name:     "G1 character set selection",
			input:    "\x1b)0text",
			expected: "text",
		},
		{
			name:     "application keypad mode",
			input:    "\x1b=text",
			expected: "text",
		},
		{
			name:     "normal keypad mode",
			input:    "\x1b>text",
			expected: "text",
		},
		{
			name:     "reset escape sequence",
			input:    "\x1bctext",
			expected: "text",
		},
		{
			name:     "ESC at end of string",
			input:    "text\x1b",
			expected: "text",
		},
		{
			name:     "multiple ANSI codes in sequence",
			input:    "\x1b[1m\x1b[32mbold green\x1b[0m",
			expected: "bold green",
		},
		{
			name:     "256 color foreground code",
			input:    "\x1b[38;5;200mcolored\x1b[0m",
			expected: "colored",
		},
		{
			name:     "mixed text and escape codes",
			input:    "before\x1b[31mred\x1b[0mafter",
			expected: "beforeredafter",
		},
		{
			name:     "other 2-char escape sequence (save cursor)",
			input:    "\x1b7text\x1b8",
			expected: "text",
		},
		{
			name:     "CSI sequence with intermediate character",
			input:    "\x1b[ @text",
			expected: "text",
		},
		{
			name:     "CSI sequence with invalid character stops processing",
			input:    "\x1b[\x10text",
			expected: "\x10text",
		},
		{
			name:     "ESC followed by non-printable character (invalid sequence, skip ESC only)",
			input:    "\x1b\x01text",
			expected: "\x01text",
		},
		{
			name:     "newline preserved",
			input:    "line1\nline2",
			expected: "line1\nline2",
		},
		{
			name:     "ANSI codes stripping preserves non-escape characters",
			input:    "\x1b[33mwarning:\x1b[0m something bad happened",
			expected: "warning: something bad happened",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := StripANSI(tt.input)
			assert.Equal(t, tt.expected, result, "StripANSI should remove all ANSI escape sequences")
		})
	}
}

func TestStripANSIIdempotent(t *testing.T) {
	// Stripping ANSI codes twice should give the same result as stripping once
	input := "\x1b[1;32mbold green\x1b[0m text"
	once := StripANSI(input)
	twice := StripANSI(once)
	assert.Equal(t, once, twice, "StripANSI should be idempotent")
}

func TestStripANSIPreservesUnicode(t *testing.T) {
	input := "\x1b[31m日本語\x1b[0m"
	result := StripANSI(input)
	assert.Equal(t, "日本語", result, "StripANSI should preserve unicode characters")
}
