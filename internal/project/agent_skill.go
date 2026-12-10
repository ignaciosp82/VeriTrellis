package project

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed agent_skill/SKILL.md
var agentSkill []byte

// InstallAgentSkill installs the embedded workflow inside the selected project.
func InstallAgentSkill(root, agent string) (string, error) {
	var directory string
	switch agent {
	case "claude-code":
		directory = ".claude"
	case "codex", "opencode":
		directory = ".agents"
	default:
		return "", errors.New("select an agent: claude-code, codex or opencode")
	}
	if err := checkLocation(root, true); err != nil {
		return "", err
	}
	parent := root
	for _, name := range []string{directory, "skills", "veritrellis"} {
		parent = filepath.Join(parent, name)
		if err := os.Mkdir(parent, 0o755); err != nil && !errors.Is(err, os.ErrExist) {
			return "", err
		}
		if err := checkLocation(parent, true); err != nil {
			return "", err
		}
	}
	path := filepath.Join(parent, "SKILL.md")
	relative := filepath.ToSlash(filepath.Join(directory, "skills", "veritrellis", "SKILL.md"))
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		if err := checkLocation(path, false); err != nil {
			return "", err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		if !bytes.Equal(content, agentSkill) {
			return "", fmt.Errorf("skill differs from the bundled version: %s", relative)
		}
		return relative, nil
	}
	if err != nil {
		return "", err
	}
	_, writeErr := file.Write(agentSkill)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return "", errors.Join(err, os.Remove(path))
	}
	return relative, nil
}
