package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	"github.com/pelletier/go-toml/v2"
)

const (
	ConfigFile      = "veritrellis.toml"
	defaultDatabase = ".veritrellis/state.db"
)

type configuration struct {
	Project struct {
		Name string `toml:"name"`
		Root string `toml:"root"`
		ID   string `toml:"id,omitempty"`
	} `toml:"project"`
	Storage struct {
		Database string `toml:"database"`
	} `toml:"storage"`
	Paths struct {
		Mappings       []string `toml:"mappings,omitempty"`
		Specifications []string `toml:"specifications,omitempty"`
		Importer       string   `toml:"importer,omitempty"`
	} `toml:"paths,omitempty"`
	Security struct {
		ExecutionMode string `toml:"execution_mode,omitempty"`
		AllowNetwork  bool   `toml:"allow_network,omitempty"`
		// MinimumSeverity is the lowest advisory severity that fails an osv-scanner profile.
		MinimumSeverity string `toml:"minimum_severity,omitempty"`
	} `toml:"security,omitempty"`
	Profiles         map[string]verificationProfile `toml:"profiles,omitempty"`
	ReusableProfiles map[string]map[string]any      `toml:"reusable_profiles,omitempty"`
	automatic        map[string]reusableProfile
	selectionIssues  map[string]string
	contexts         *executionContexts
	Git              struct {
		BaseRevision string `toml:"base_revision,omitempty"`
	} `toml:"git,omitempty"`
	Evidence struct {
		Trust evidenceTrust `toml:"trust,omitempty"`
	} `toml:"evidence,omitempty"`
	Impact struct {
		Graph string `toml:"graph,omitempty"`
	} `toml:"impact,omitempty"`
	Quality struct {
		// MinimumAttempts is how many passing or failing attempts a mixed check needs to be flagged as flaky.
		MinimumAttempts *int `toml:"minimum_attempts,omitempty"`
	} `toml:"quality,omitempty"`
	Mutation struct {
		// MinimumScore is the lowest mutation score, in percent, that passes a mutation-json profile.
		MinimumScore *int `toml:"minimum_score,omitempty"`
	} `toml:"mutation,omitempty"`
	Suggestions struct {
		// Provider ranks test suggestions. Only "local", the default, exists.
		Provider string `toml:"provider,omitempty"`
	} `toml:"suggestions,omitempty"`
	MCP struct {
		// AllowVerificationRequests lets MCP clients record verification requests for a person to approve.
		AllowVerificationRequests bool `toml:"allow_verification_requests,omitempty"`
		// AllowMappingProposals lets MCP clients propose test links for a person to apply.
		AllowMappingProposals bool `toml:"allow_mapping_proposals,omitempty"`
		// AllowManualEvidenceProposals lets MCP clients draft manual reviews for a person to confirm.
		AllowManualEvidenceProposals bool `toml:"allow_manual_evidence_proposals,omitempty"`
	} `toml:"mcp,omitempty"`
}

type Initialization struct {
	Name           string
	Database       string
	GitRoot        string
	Specifications []string
	Frameworks     []string
}

// Initialize prepares local state without overwriting a user's configuration.
func Initialize(ctx context.Context, root string) (Initialization, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return Initialization{}, err
	}
	configPath := filepath.Join(root, ConfigFile)
	cfg, exists, err := loadConfiguration(configPath, filepath.Base(root))
	if err != nil {
		return Initialization{}, fmt.Errorf("read %s: %w", ConfigFile, err)
	}
	result, err := discover(root)
	if err != nil {
		return Initialization{}, fmt.Errorf("discover project: %w", err)
	}
	result.Name, result.Database = cfg.Project.Name, cfg.Storage.Database
	if err := initializeDatabase(ctx, root, result.Database, result.Name); err != nil {
		return Initialization{}, fmt.Errorf("initialize database: %w", err)
	}
	if !exists {
		if cfg.Project.ID, err = newProjectID(); err != nil {
			return Initialization{}, err
		}
		data, err := toml.Marshal(cfg)
		if err != nil {
			return Initialization{}, err
		}
		if err := publishConfiguration(configPath, data); err != nil {
			// A concurrent initializer may have published the same configuration.
			if !errors.Is(err, os.ErrExist) {
				return Initialization{}, fmt.Errorf("create %s: %w", ConfigFile, err)
			}
			current, _, readErr := loadConfiguration(configPath, result.Name)
			// Concurrent initializers generate different identifiers; either one is valid.
			current.Project.ID = cfg.Project.ID
			if readErr != nil || !reflect.DeepEqual(current, cfg) {
				return Initialization{}, fmt.Errorf("%s changed during initialization", ConfigFile)
			}
		}
	}
	return result, nil
}

func loadConfiguration(path, defaultName string) (configuration, bool, error) {
	var cfg configuration
	cfg.Project.Name = defaultName
	cfg.Project.Root = "."
	cfg.Storage.Database = defaultDatabase
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, false, nil
	}
	if err != nil {
		return cfg, true, err
	}
	if !info.Mode().IsRegular() || isLink(info) {
		return cfg, true, errors.New("configuration must be a regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, true, err
	}
	cfg, err = parseConfiguration(data, defaultName)
	return cfg, true, err
}

func parseConfiguration(data []byte, defaultName string) (configuration, error) {
	var cfg configuration
	cfg.Project.Name = defaultName
	cfg.Project.Root = "."
	cfg.Storage.Database = defaultDatabase
	err := unmarshalTOML(data, &cfg)
	if err == nil && (cfg.Project.Name == "" || cfg.Project.Root != ".") {
		err = errors.New("project name must be nonempty and project root must be '.'")
	}
	if err == nil {
		err = cfg.validateEvidence()
	}
	if err == nil {
		err = validateImpactSetting(cfg.Impact.Graph)
	}
	if err == nil {
		err = validateMinimumSeverity(cfg.Security.MinimumSeverity)
	}
	if err == nil && cfg.Quality.MinimumAttempts != nil {
		err = validateMinimumAttempts(*cfg.Quality.MinimumAttempts)
	}
	if err == nil && cfg.Mutation.MinimumScore != nil {
		err = validateMinimumScore(*cfg.Mutation.MinimumScore)
	}
	if err == nil && len(cfg.ReusableProfiles) > 0 {
		err = cfg.expandReusableProfiles()
	}
	return cfg, err
}

// byteOrderMark starts the UTF-8 files that some Windows editors save.
var byteOrderMark = []byte("\ufeff")

func unmarshalTOML(data []byte, value any) error {
	return toml.Unmarshal(bytes.TrimPrefix(data, byteOrderMark), value)
}

func publishConfiguration(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".veritrellis-config-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	// The file is part of the project, so give it the usual permissions.
	if err := errors.Join(writeErr, file.Chmod(0o644), file.Close()); err != nil {
		return err
	}
	// Link publishes the complete file without replacing an existing configuration.
	err = os.Link(file.Name(), path)
	if err == nil || errors.Is(err, os.ErrExist) {
		return err
	}
	// Some file systems, such as exFAT, have no hard links.
	target, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, writeErr = target.Write(data)
	if err := errors.Join(writeErr, target.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}
