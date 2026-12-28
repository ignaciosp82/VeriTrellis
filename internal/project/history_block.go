package project

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"io"
	"sync"
)

const (
	historyBlockPrefix = "\x01Z"
	historyBlockHeader = 6
	historyCompressMin = 512
)

var (
	errHistoryBlock = errors.New("invalid or unsupported history block")
	historyReaders  sync.Pool // io.ReadCloser implementing zlib.Resetter
	historyWriters  = sync.Pool{New: func() any {
		w, err := zlib.NewWriterLevel(io.Discard, zlib.BestSpeed)
		if err != nil {
			panic(err)
		} // constant, supported level
		return w
	}}
)

// JSON objects remain a valid representation, including in upgraded databases.
// Pool the compressor, never the source or destination buffers.
func encodeHistoryBlock(raw []byte) ([]byte, error) {
	if len(raw) == 0 || len(raw) > historyMaxPayload {
		return nil, errHistoryLimit
	}
	if len(raw) < historyCompressMin {
		return raw, nil
	}
	var buf bytes.Buffer
	buf.WriteString(historyBlockPrefix)
	buf.Write(binary.BigEndian.AppendUint32(nil, uint32(len(raw))))
	w := historyWriters.Get().(*zlib.Writer)
	w.Reset(&buf)
	if _, err := w.Write(raw); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	w.Reset(io.Discard)
	historyWriters.Put(w)
	if buf.Len() >= len(raw) {
		return raw, nil
	}
	return buf.Bytes(), nil
}

// Diagnostics need only the first six bytes. The declared length is not
// trusted by the reader, which independently validates the complete stream.
func historyBlockSize(prefix []byte, stored int) (raw int, compressed bool, err error) {
	if stored < 1 || stored > historyMaxPayload {
		return 0, false, errHistoryLimit
	}
	if len(prefix) > 0 && prefix[0] == '{' {
		return stored, false, nil
	}
	if stored <= historyBlockHeader || len(prefix) < historyBlockHeader || !bytes.HasPrefix(prefix, []byte(historyBlockPrefix)) {
		return 0, false, errHistoryBlock
	}
	size := binary.BigEndian.Uint32(prefix[2:])
	if size > historyMaxPayload {
		return 0, false, errHistoryLimit
	}
	if size < historyCompressMin || int(size) <= stored {
		return 0, false, errHistoryBlock
	}
	return int(size), true, nil
}

func decodeHistoryBlock(payload []byte, remaining int) ([]byte, error) {
	size, compressed, err := historyBlockSize(payload, len(payload))
	if err != nil {
		return nil, err
	}
	if size > remaining {
		return nil, errHistoryLimit
	}
	if !compressed {
		return payload, nil
	}
	src := bytes.NewReader(payload[historyBlockHeader:])
	// Detach the source before pooling so a reader cannot retain a large
	// compressed payload. Discard readers that encountered malformed data.
	var r io.ReadCloser
	if cached := historyReaders.Get(); cached != nil {
		r = cached.(io.ReadCloser)
		err = r.(zlib.Resetter).Reset(src, nil)
	} else {
		r, err = zlib.NewReader(src)
	}
	if err != nil {
		return nil, err
	}

	// Reading one extra byte forces EOF and verification of the zlib trailer.
	raw, err := io.ReadAll(io.LimitReader(r, int64(size)+1))
	closeErr := r.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if len(raw) != size || src.Len() != 0 {
		return nil, errHistoryBlock
	}
	src.Reset(nil)
	historyReaders.Put(r)
	return raw, nil
}
