// Package config provides functionality for loading and validating the
// configuration of the uncloak application. It supports reading configuration
// from YAML files, applying default values, and validating the configuration
// fields.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/goccy/go-yaml"

	"github.com/engmtcdrm/uncloak/internal/config/validate"
	"github.com/engmtcdrm/uncloak/internal/gitdiff"
	"github.com/engmtcdrm/uncloak/internal/gocover"
)

var (
	// DefaultConfig is the default configuration used when no config file is
	// found.
	DefaultConfig = Config{
		Version:           0,
		CoverageThreshold: 80.0,
		GitDiffOptions:    gitdiff.DefaultOptions,
		GoTestOptions:     gocover.DefaultOptions,
	}

	// ErrConfigFileEmpty is returned when the configuration file is empty.
	ErrConfigFileEmpty = errors.New("config file is empty. Delete it or add valid configuration content")

	validFilenames = []string{".uncloak.yml", ".uncloak.yaml"}
	validVersions  = []int{0}
)

// Config represents the configuration of the uncloak application.
type Config struct {
	Version           int             `yaml:"version"`              // Version of the config file format.
	CoverageThreshold float64         `yaml:"coverage-threshold"`   // Minimum coverage threshold.
	GoTestOptions     gocover.Options `yaml:"go-test"`              // Go test options for coverage analysis.
	Exclusions        []string        `yaml:"exclusions,omitempty"` // List of file patterns to exclude from analysis.

	CoverageFile   string          `yaml:"-"` // CoverageFile is used for specifying the Go coverage file path.
	Debug          bool            `yaml:"-"` // Debug is used for enabling debug output.
	GitDiffOptions gitdiff.Options `yaml:"-"` // GitDiffOptions is used for Git-related configuration.
	Path           string          `yaml:"-"` // Path is used for specifying the config file path.
}

// ValidationError represents an error related to the configuration validation.
type ValidationError struct {
	Message string
	Cause   error
}

// Error implements the error interface for [ValidationError].
func (e *ValidationError) Error() string {
	return "config validation: " + e.Message
}

// Unwrap implements the unwrap method for [ValidationError], returning the
// underlying cause.
func (e *ValidationError) Unwrap() error {
	return e.Cause
}

// IsExclusionFile checks if the given file matches any of the exclusion
// patterns in the config.
func (cfg *Config) IsExclusionFile(file string) bool {
	for _, exclusion := range cfg.Exclusions {
		if file == exclusion {
			return true
		}

		matched, _ := doublestar.Match(exclusion, file)
		if matched {
			return true
		}
	}

	return false
}

// Load reads the configuration from the first available config file and returns
// a Config struct.
func Load() (*Config, error) {
	for _, name := range validFilenames {
		path, err := filepath.Abs(name)
		if err != nil {
			return nil, err
		}

		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return &Config{Path: path}, err
		}

		cfg, err := load(bytes.NewReader(data))
		if err != nil {
			return &Config{Path: path}, err
		}

		cfg.Path = path

		return cfg, nil
	}

	cfg := DefaultConfig

	return &cfg, nil
}

// Validate checks the configuration for any invalid values and returns an error
// if any are found.
func Validate(cfg *Config) error {
	if !slices.Contains(validVersions, cfg.Version) {
		message := fmt.Sprintf("unsupported config version: %d", cfg.Version)
		return &ValidationError{Message: message}
	}

	if cfg.GoTestOptions.Count < 0 {
		message := fmt.Sprintf("go-test.count must be non-negative, got %d", cfg.GoTestOptions.Count)
		return &ValidationError{Message: message}
	}

	err := validate.CoverageThreshold(cfg.CoverageThreshold)
	if err != nil {
		return &ValidationError{
			Message: "coverage-threshold: " + err.Error(),
			Cause:   err,
		}
	}

	if cfg.GoTestOptions.CoverMode != "" && !gocover.IsValidCoverMode(cfg.GoTestOptions.CoverMode) {
		var validModes bytes.Buffer
		for i, mode := range gocover.ValidCoverModes() {
			if i > 0 {
				validModes.WriteString(", ")
			}

			validModes.WriteString(mode.String())
		}

		message := fmt.Sprintf("go-test.cover-mode is not empty and must be one of %s, got %q", validModes.String(), cfg.GoTestOptions.CoverMode)
		return &ValidationError{Message: message}
	}

	if cfg.GoTestOptions.Timeout < 0 {
		message := fmt.Sprintf("go-test.timeout must be non-negative, got %v", cfg.GoTestOptions.Timeout)
		return &ValidationError{Message: message}
	}

	return nil
}

// ValidFilenames returns the configuration filenames in discovery order.
func ValidFilenames() []string {
	return slices.Clone(validFilenames)
}

// load reads the configuration from the provided reader and returns a [Config]
// struct. If the configuration is invalid, it returns an error.
func load(r *bytes.Reader) (*Config, error) {
	cfg := DefaultConfig
	dec := yaml.NewDecoder(r, yaml.DisallowUnknownField())
	err := dec.Decode(&cfg)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, ErrConfigFileEmpty
		}

		return nil, err
	}

	if err := Validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
