package project

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"unicode/utf8"
)

type definition interface {
	requirementVersion | criterionVersion | historyProfile | historyMapping | historyContext
}

func frameText(dst []byte, s string) []byte {
	dst = binary.BigEndian.AppendUint64(dst, uint64(len(s)))
	return append(dst, s...)
}

// The schema fixes field order. Never let a Go field rename change stored IDs.
func definitionID[T definition](project string, value T) string {
	var kind string
	var fields []string
	switch v := any(value).(type) {
	case requirementVersion:
		kind = "requirement"
		fields = []string{v.ID, v.ContentDigest}
	case criterionVersion:
		kind = "criterion"
		fields = []string{v.RequirementID, v.RequirementVersion, v.CriterionID, v.ContentDigest}
	case historyProfile:
		kind = "profile"
		fields = []string{v.Name, v.DefinitionDigest}
	case historyMapping:
		kind = "mapping"
		fields = []string{v.CriterionVersion, v.ProfileVersion, v.CaseID, v.ManualFingerprint}
	case historyContext:
		kind = "context"
		fields = []string{v.Approval, v.Portable, v.Strict}
	}
	// Typical definitions contain a few hexadecimal IDs. Longer fields
	// grow through append without changing the canonical framing.
	var scratch [256]byte
	payload := scratch[:0]
	for _, field := range fields {
		if !utf8.ValidString(field) {
			return ""
		}
		payload = frameText(payload, field)
	}
	return objectID(project, kind, 1, payload)
}

// Hash the payload separately from header construction to avoid copying large
// artifacts into a second buffer. The digest covers the concatenation.
func objectID(project, kind string, schema uint32, payload []byte) string {
	if project == "" || kind == "" || schema == 0 || !utf8.ValidString(project) || !utf8.ValidString(kind) {
		return ""
	}
	var scratch [128]byte
	header := frameText(append(scratch[:0], "vt-history\x00"...), project)
	header = frameText(header, kind)
	header = binary.BigEndian.AppendUint32(header, schema)
	header = binary.BigEndian.AppendUint64(header, uint64(len(payload)))
	sum := sha256.New()
	sum.Write(header)
	sum.Write(payload)
	var digest [sha256.Size]byte
	return hex.EncodeToString(sum.Sum(digest[:0]))
}

type artifactKey struct{ project, id string }

type historyArtifacts map[artifactKey][]byte

func (a *historyArtifacts) retain(project string, data []byte) (string, error) {
	id := objectID(project, "artifact", 1, data)
	if id == "" {
		return "", fmt.Errorf("invalid artifact project")
	}
	if prior, ok := (*a)[artifactKey{project, id}]; ok {
		if !bytes.Equal(prior, data) {
			return "", fmt.Errorf("corrupt artifact %q", id)
		}
		return id, nil
	}
	if *a == nil {
		*a = make(historyArtifacts)
	}
	(*a)[artifactKey{project, id}] = bytes.Clone(data)
	return id, nil
}

func (a historyArtifacts) read(project, id string) ([]byte, error) {
	data, ok := a[artifactKey{project, id}]
	if !ok || id == "" || objectID(project, "artifact", 1, data) != id {
		return nil, fmt.Errorf("missing or corrupt artifact %q", id)
	}
	return bytes.Clone(data), nil
}
