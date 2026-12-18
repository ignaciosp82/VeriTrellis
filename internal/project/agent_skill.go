package project

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

//go:embed agent_skill
var agentSkillFS embed.FS

const (
	agentSkillName     = "veritrellis"
	agentSkillManifest = ".veritrellis-skill.json"
	// DefaultAgent installs into the shared Agent Skills location.
	DefaultAgent = "agents"
)

// agentSkillRoots maps each supported agent to the project directory it
// reads skills from. Most agents share the open Agent Skills location.
var agentSkillRoots = map[string]string{
	"agents":      ".agents/skills",
	"amp":         ".agents/skills",
	"claude-code": ".claude/skills",
	"cline":       ".agents/skills",
	"codex":       ".agents/skills",
	"continue":    ".continue/skills",
	"copilot":     ".agents/skills",
	"cursor":      ".agents/skills",
	"gemini-cli":  ".agents/skills",
	"goose":       ".agents/skills",
	"junie":       ".agents/skills",
	"kiro":        ".kiro/skills",
	"opencode":    ".agents/skills",
	"pi":          ".agents/skills",
	"thinkrail":   ".claude/skills",
	"trae":        ".trae/skills",
	"windsurf":    ".agents/skills",
}

// legacySkillHashes lists the SKILL.md files that releases installed before
// the manifest existed (v0.1.0 to v0.4.0 and later development builds). An
// unedited copy of one of them is safe to replace.
var legacySkillHashes = []string{
	"7c0c8ef12058fa311c23e5b3783f194a387362d8b99a1314787257b4fde94696",
	"2a664563315f57ce71dfcb07dea5a916c8d55ad5b4afac9a6d126b5aa7678ff4",
}

// Skill installation states reported for each target directory.
const (
	SkillInstalled = "installed"
	SkillUpdated   = "updated"
	SkillReplaced  = "replaced"
	SkillCurrent   = "current"
	SkillMissing   = "missing"
	SkillOutdated  = "outdated"
	SkillEdited    = "edited"
)

// SkillResult describes one installed copy of the skill.
type SkillResult struct {
	Path   string   `json:"path"`
	State  string   `json:"state"`
	Edited []string `json:"edited,omitempty"`
}

// SkillOptions selects how InstallAgentSkill treats existing copies.
type SkillOptions struct {
	// Force replaces files with local edits.
	Force bool
	// Check reports the state of each copy without writing anything.
	Check bool
}

type skillManifest struct {
	Files map[string]string `json:"files"`
}

// AgentNames returns the supported agent names in order.
func AgentNames() []string {
	names := make([]string, 0, len(agentSkillRoots))
	for name := range agentSkillRoots {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// AgentSkillFiles returns the bundled skill files by relative path.
func AgentSkillFiles() (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(agentSkillFS, "agent_skill", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := agentSkillFS.ReadFile(name)
		files[strings.TrimPrefix(name, "agent_skill/")] = content
		return err
	})
	return files, err
}

// skillHash identifies content independently of line endings, so a checkout
// that converts LF to CRLF does not look like a local edit.
func skillHash(content []byte) string {
	sum := sha256.Sum256(bytes.ReplaceAll(content, []byte("\r\n"), []byte("\n")))
	return hex.EncodeToString(sum[:])
}

type skillPlan struct {
	result  SkillResult
	dir     string
	write   []string
	remove  []string
	refresh bool
}

// InstallAgentSkill installs, updates or checks the bundled skill for each
// selected agent. Agents that share a directory are handled once. Unless
// forced, nothing is written when any copy has local edits.
func InstallAgentSkill(root string, agents []string, options SkillOptions) ([]SkillResult, error) {
	if options.Force && options.Check {
		return nil, errors.New("--force and --check cannot be combined")
	}
	if len(agents) == 0 {
		agents = []string{DefaultAgent}
	}
	var dirs []string
	for _, agent := range agents {
		dir, ok := agentSkillRoots[agent]
		if !ok {
			return nil, fmt.Errorf("unknown agent %q: choose %s", agent, strings.Join(AgentNames(), ", "))
		}
		if !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	if err := checkLocation(root, true); err != nil {
		return nil, err
	}
	bundled, err := AgentSkillFiles()
	if err != nil {
		return nil, err
	}
	var plans []skillPlan
	var edited []string
	for _, dir := range dirs {
		plan, err := planSkill(root, dir, bundled, options.Force)
		if err != nil {
			return nil, err
		}
		if plan.result.State == SkillEdited {
			edited = append(edited, plan.result.Path)
		}
		plans = append(plans, plan)
	}
	results := make([]SkillResult, len(plans))
	for i, plan := range plans {
		results[i] = plan.result
	}
	if options.Check {
		return results, nil
	}
	if len(edited) > 0 {
		return results, fmt.Errorf("skill has local edits in %s: review them, then rerun with --force to replace them", strings.Join(edited, ", "))
	}
	for i, plan := range plans {
		state, err := applySkill(root, plan, bundled)
		if err != nil {
			return nil, err
		}
		results[i].State = state
	}
	return results, nil
}

func planSkill(root, dir string, bundled map[string][]byte, force bool) (skillPlan, error) {
	relative := path.Join(dir, agentSkillName)
	plan := skillPlan{dir: relative, result: SkillResult{Path: relative}}
	base := filepath.Join(root, filepath.FromSlash(relative))
	manifest := skillManifest{}
	if err := checkSkillParents(root, path.Join(relative, agentSkillManifest)); err != nil {
		return plan, err
	}
	data, err := os.ReadFile(filepath.Join(base, agentSkillManifest))
	switch {
	case err == nil:
		if err := checkLocation(filepath.Join(base, agentSkillManifest), false); err != nil {
			return plan, err
		}
		err = json.Unmarshal(data, &manifest)
		for name := range manifest.Files {
			if err == nil && !validSkillName(name) {
				err = fmt.Errorf("invalid file name %q", name)
			}
		}
		if err != nil && !force {
			return plan, fmt.Errorf("read %s: %w; rerun with --force to rewrite it", path.Join(relative, agentSkillManifest), err)
		}
		if err != nil {
			// A forced installation replaces every file and rewrites the manifest.
			manifest = skillManifest{Files: map[string]string{}}
		}
	case !errors.Is(err, os.ErrNotExist):
		return plan, err
	}
	present, changed := 0, false
	var edited []string
	names := make([]string, 0, len(bundled))
	for name := range bundled {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := checkSkillParents(root, path.Join(relative, name)); err != nil {
			return plan, err
		}
		target := filepath.Join(base, filepath.FromSlash(name))
		content, err := os.ReadFile(target)
		if errors.Is(err, os.ErrNotExist) {
			plan.write = append(plan.write, name)
			continue
		}
		if err != nil {
			return plan, err
		}
		if err := checkLocation(target, false); err != nil {
			return plan, err
		}
		present++
		hash := skillHash(content)
		switch {
		case hash == skillHash(bundled[name]):
		case hash == manifest.Files[name] || manifest.Files == nil && name == "SKILL.md" && slices.Contains(legacySkillHashes, hash):
			plan.write = append(plan.write, name)
			changed = true
		default:
			edited = append(edited, name)
			plan.write = append(plan.write, name)
		}
	}
	for name, hash := range manifest.Files {
		if _, ok := bundled[name]; ok {
			continue
		}
		if err := checkSkillParents(root, path.Join(relative, name)); err != nil {
			return plan, err
		}
		target := filepath.Join(base, filepath.FromSlash(name))
		content, err := os.ReadFile(target)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return plan, err
		}
		if err := checkLocation(target, false); err != nil {
			return plan, err
		}
		present++
		if skillHash(content) == hash || force {
			plan.remove = append(plan.remove, name)
			changed = true
		}
	}
	plan.refresh = len(plan.write) > 0 || len(plan.remove) > 0 || !sameManifest(manifest, bundled)
	switch {
	case len(edited) > 0 && !force:
		plan.result.State, plan.result.Edited = SkillEdited, edited
	case len(edited) > 0:
		plan.result.State, plan.result.Edited = SkillReplaced, edited
	case present == 0:
		plan.result.State = SkillMissing
	case changed || len(plan.write) > 0:
		plan.result.State = SkillOutdated
	default:
		plan.result.State = SkillCurrent
	}
	return plan, nil
}

// validSkillName accepts only plain relative paths inside the skill
// directory, because the manifest is project content that anyone can edit.
func validSkillName(name string) bool {
	if name == "" || name == agentSkillManifest || strings.ContainsAny(name, "\\:") || path.IsAbs(name) || path.Clean(name) != name {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}

// checkSkillParents refuses a project-relative file path whose existing
// parent directories include a link or a non-directory.
func checkSkillParents(root, relative string) error {
	parent := root
	parts := strings.Split(relative, "/")
	for _, name := range parts[:len(parts)-1] {
		parent = filepath.Join(parent, name)
		info, err := os.Lstat(parent)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if isLink(info) || !info.IsDir() {
			return fmt.Errorf("unexpected file type at %s", parent)
		}
	}
	return nil
}

func sameManifest(manifest skillManifest, bundled map[string][]byte) bool {
	if len(manifest.Files) != len(bundled) {
		return false
	}
	for name, content := range bundled {
		if manifest.Files[name] != skillHash(content) {
			return false
		}
	}
	return true
}

// applySkill writes a plan and returns the resulting state.
func applySkill(root string, plan skillPlan, bundled map[string][]byte) (string, error) {
	state := plan.result.State
	switch state {
	case SkillMissing:
		state = SkillInstalled
	case SkillOutdated:
		state = SkillUpdated
	}
	if !plan.refresh {
		return state, nil
	}
	for _, name := range plan.write {
		if err := writeSkillFile(root, path.Join(plan.dir, name), bundled[name]); err != nil {
			return "", err
		}
	}
	for _, name := range plan.remove {
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(path.Join(plan.dir, name)))); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	manifest := skillManifest{Files: map[string]string{}}
	for name, content := range bundled {
		manifest.Files[name] = skillHash(content)
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return "", err
	}
	return state, writeSkillFile(root, path.Join(plan.dir, agentSkillManifest), append(data, '\n'))
}

// writeSkillFile creates the parent directories of a project-relative path,
// refusing links, and replaces the regular file at that path.
func writeSkillFile(root, relative string, content []byte) error {
	parent := root
	parts := strings.Split(relative, "/")
	for _, name := range parts[:len(parts)-1] {
		parent = filepath.Join(parent, name)
		if err := os.Mkdir(parent, 0o755); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
		if err := checkLocation(parent, true); err != nil {
			return err
		}
	}
	target := filepath.Join(parent, parts[len(parts)-1])
	if info, err := os.Lstat(target); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unexpected file type at %s", target)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	temp, err := os.CreateTemp(parent, ".vt-skill-*")
	if err != nil {
		return err
	}
	_, writeErr := temp.Write(content)
	if err := errors.Join(writeErr, temp.Close()); err != nil {
		return errors.Join(err, os.Remove(temp.Name()))
	}
	if err := os.Chmod(temp.Name(), 0o644); err != nil {
		return errors.Join(err, os.Remove(temp.Name()))
	}
	if err := os.Rename(temp.Name(), target); err != nil {
		return errors.Join(err, os.Remove(temp.Name()))
	}
	return nil
}
