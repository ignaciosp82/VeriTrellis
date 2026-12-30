//go:build goexperiment.jsonv2

package project

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
)

type templateWriter struct {
	buf bytes.Buffer
}

func (w *templateWriter) Write(p []byte) (int, error) {
	if len(p) > historyMaxPayload-w.buf.Len() {
		return 0, errHistoryLimit
	}
	return w.buf.Write(p)
}

// Stream into the final buffer. json.Marshal grows a temporary encoding and
// clones it, briefly retaining multiple copies of a multi-megabyte template.
// The hint covers typical per-check definitions, IDs and selections. It is
// independent of the actual encoded size check in writeCompact.
func encodeGroupTemplate(t groupTemplate) ([]byte, error) {
	var w templateWriter
	w.buf.Grow(min(1600*len(t.Checks), historyMaxPayload))
	if err := jsonv2.MarshalWrite(&w, t, json.DefaultOptionsV1()); err != nil {
		return nil, err
	}
	return w.buf.Bytes(), nil
}
