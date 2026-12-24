package main

import (
	"bytes"
	"fmt"
	"io"
	"unicode"
	"unicode/utf8"
)

// visibleText writes control characters as visible escapes. Requirement text
// comes from files that other people edit, and a terminal would obey sequences
// in it that move the cursor or hide the lines a person is about to approve.
// Tabs and line endings stay as they are.
type visibleText struct{ out io.Writer }

func (w visibleText) Write(data []byte) (int, error) {
	if _, err := w.out.Write(escapeControls(data)); err != nil {
		return 0, err
	}
	return len(data), nil
}

func escapeControls(data []byte) []byte {
	if bytes.IndexFunc(data, unicode.IsControl) < 0 {
		return data
	}
	escaped := make([]byte, 0, len(data)+16)
	for i := 0; i < len(data); {
		r, size := utf8.DecodeRune(data[i:])
		lineEnd := r == '\r' && (i+1 == len(data) || data[i+1] == '\n')
		if unicode.IsControl(r) && r != '\n' && r != '\t' && !lineEnd {
			escaped = fmt.Appendf(escaped, `\x%02x`, r)
		} else {
			escaped = append(escaped, data[i:i+size]...)
		}
		i += size
	}
	return escaped
}
