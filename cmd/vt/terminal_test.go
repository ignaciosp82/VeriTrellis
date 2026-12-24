package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestVisibleTextEscapesControlCharacters(t *testing.T) {
	for input, want := range map[string]string{
		"add REQ-1 \x1b[2K\x1b[1Ahidden\n":     `add REQ-1 \x1b[2K\x1b[1Ahidden` + "\n",
		"shown\rfake\r\nnext\tcell\n":          `shown\x0dfake` + "\r\nnext\tcell\n",
		"bell\a delete\x7f csi\u009b31m\n":     `bell\x07 delete\x7f csi\x9b31m` + "\n",
		"Criterio de aceptación — ñ 日本 \xff\n": "Criterio de aceptación — ñ 日本 \xff\n",
	} {
		var out bytes.Buffer
		n, err := fmt.Fprint(visibleText{&out}, input)
		if err != nil || n != len(input) || out.String() != want {
			t.Errorf("wrote %q (%d, %v), want %q", out.String(), n, err, want)
		}
	}
}
