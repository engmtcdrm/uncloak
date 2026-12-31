package config

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"os/user"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/engmtcdrm/uncloak/internal/config/validate"
	"github.com/engmtcdrm/uncloak/internal/gocover"
	"github.com/engmtcdrm/uncloak/internal/testing/testconfig"
	"github.com/stretchr/testify/require"
)

// Tests for [ValidationError.Error] function.
func Test_ValidationError_Error(t *testing.T) {
	t.Run("should return the error message", func(t *testing.T) {
		err := &ValidationError{Message: "invalid config"}
		require.Equal(t, "config validation: invalid config", err.Error())
	})
}

// Tests for [Config.IsExclusionFile] function.
func Test_Config_IsExclusionFile(t *testing.T) {
	t.Run("should return true for exact match", func(t *testing.T) {
		cfg := &Config{
			Exclusions: []string{"main.go", "utils/*random.go"},
		}

		require.True(t, cfg.IsExclusionFile("main.go"))
		require.True(t, cfg.IsExclusionFile("utils/some_random.go"))
	})

	t.Run("should return true for glob match", func(t *testing.T) {
		cfg := &Config{
			Exclusions: []string{"**/internal/**"},
		}

		require.True(t, cfg.IsExclusionFile("src/internal/file.go"))
		require.True(t, cfg.IsExclusionFile("internal/file.go"))
	})

	t.Run("should return false for non-matching files", func(t *testing.T) {
		cfg := &Config{
			Exclusions: []string{"main.go", "**/internal/**"},
		}

		require.False(t, cfg.IsExclusionFile("utils/helper.go"))
		require.False(t, cfg.IsExclusionFile("src/external/file.go"))
	})
}

// Tests for [Load] function.
func Test_Load(t *testing.T) {
	t.Run("should load valid config file", func(t *testing.T) {
		tempDir := t.TempDir()
		configPath := testconfig.CreateConfigFile(t, tempDir, testconfig.ValidYaml)

		expectedConfig := &Config{
			Version:           0,
			CoverageThreshold: DefaultConfig.CoverageThreshold,
			Exclusions:        []string{"main.go", "**/internal/**"},
			GitDiffOptions:    DefaultConfig.GitDiffOptions, // Default value should be set
			GoTestOptions:     DefaultConfig.GoTestOptions,  // Default value should be set
			Path:              configPath,
		}

		t.Chdir(tempDir)
		cfg, err := Load()
		require.NoError(t, err)
		require.NotNil(t, cfg)
		require.Equal(t, expectedConfig, cfg)
	})

	t.Run("should load go-test options from yaml", func(t *testing.T) {
		tempDir := t.TempDir()
		configPath := testconfig.CreateConfigFile(t, tempDir, testconfig.ValidGoTestOptionsYaml)

		goTestOptions := gocover.DefaultOptions
		goTestOptions.Count = 3
		goTestOptions.Timeout = 30 * time.Second
		goTestOptions.Verbose = true

		expectedConfig := &Config{
			Version:           0,
			CoverageThreshold: DefaultConfig.CoverageThreshold,
			GoTestOptions:     goTestOptions,
			GitDiffOptions:    DefaultConfig.GitDiffOptions,
			Path:              configPath,
		}

		t.Chdir(tempDir)
		cfg, err := Load()
		require.NoError(t, err)
		require.NotNil(t, cfg)
		require.Equal(t, expectedConfig, cfg)
	})

	t.Run("should return default config if no config file found", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)

		expectedConfig := DefaultConfig

		cfg, err := Load()
		require.NoError(t, err)
		require.NotNil(t, cfg)
		require.Equal(t, &expectedConfig, cfg)
	})

	t.Run("should return error on unreadable config file", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Skipping test on Windows due to permission issues with temp directories.")
		}

		user, err := user.Current()
		require.NoError(t, err)

		if user.Uid == "0" {
			t.Skip("Skipping test because user is root and permission changes are ignored by root")
		}

		tempDir := t.TempDir()
		configFilePath := testconfig.CreateConfigFile(t, tempDir, testconfig.ValidYaml)

		err = os.Chmod(configFilePath, 0000)
		require.NoError(t, err, "Failed to change file permissions")

		t.Chdir(tempDir)
		cfg, err := Load()
		require.Error(t, err)
		require.ErrorIs(t, err, os.ErrPermission)
		require.NotEmpty(t, cfg)
		require.Equal(t, configFilePath, cfg.Path)
	})

	t.Run("should return error on invalid YAML", func(t *testing.T) {
		tempDir := t.TempDir()
		configFilePath := testconfig.CreateConfigFile(t, tempDir, testconfig.InvalidUnknownFieldYaml)

		t.Chdir(tempDir)
		cfg, err := Load()
		require.Error(t, err)
		require.NotEmpty(t, cfg)
		require.Equal(t, configFilePath, cfg.Path)
	})

	t.Run("should return error if config validation fails", func(t *testing.T) {
		tempDir := t.TempDir()
		configFilePath := testconfig.CreateConfigFile(t, tempDir, testconfig.InvalidCoverageThresholdYaml)

		t.Chdir(tempDir)
		cfg, err := Load()
		require.Error(t, err)
		require.NotEmpty(t, cfg)
		require.Equal(t, configFilePath, cfg.Path)
		require.Contains(t, err.Error(), "must be between 0 and 100")
	})

	t.Run("should return error if config file is empty", func(t *testing.T) {
		tempDir := t.TempDir()
		configFilePath := testconfig.CreateConfigFile(t, tempDir, testconfig.InvalidEmptyYaml)

		t.Chdir(tempDir)
		cfg, err := Load()
		require.Error(t, err)
		require.ErrorIs(t, err, ErrConfigFileEmpty)
		require.NotEmpty(t, cfg)
		require.Equal(t, configFilePath, cfg.Path)
	})
}

// Tests for [Validate] function.
func Test_Validate(t *testing.T) {
	validationErr := &ValidationError{}
	coverageErr := &validate.CoverageThresholdError{}

	t.Run("should return no error for valid config", func(t *testing.T) {
		cfg := &DefaultConfig
		err := Validate(cfg)
		require.NoError(t, err)
	})

	t.Run("should return error if version is not 0", func(t *testing.T) {
		cfg := &Config{
			Version: 1,
		}
		err := Validate(cfg)
		require.Error(t, err)
		require.ErrorAs(t, err, &validationErr)
		require.Contains(t, err.Error(), "unsupported config version")
	})

	t.Run("should return error if coverage-threshold is negative", func(t *testing.T) {
		cfg := &Config{
			CoverageThreshold: -1.0,
		}
		err := Validate(cfg)
		require.Error(t, err)
		require.ErrorAs(t, err, &validationErr)
		require.ErrorAs(t, err, &coverageErr)
		require.Contains(t, err.Error(), "must be between 0 and 100")
	})

	t.Run("should return error if coverage-threshold is greater than 100", func(t *testing.T) {
		cfg := &Config{
			CoverageThreshold: 101.0,
		}
		err := Validate(cfg)
		require.Error(t, err)
		require.ErrorAs(t, err, &validationErr)
		require.ErrorAs(t, err, &coverageErr)
		require.Contains(t, err.Error(), "must be between 0 and 100")
	})

	t.Run("should return error if coverage-threshold is NaN", func(t *testing.T) {
		cfg := &Config{
			CoverageThreshold: math.NaN(),
		}
		err := Validate(cfg)
		require.Error(t, err)
		require.ErrorAs(t, err, &validationErr)
		require.ErrorAs(t, err, &coverageErr)
		require.Contains(t, err.Error(), "must not be NaN")
	})

	t.Run("should return error if go-test.timeout is negative", func(t *testing.T) {
		cfg := &Config{
			GoTestOptions: gocover.Options{
				Timeout: -1,
			},
		}
		err := Validate(cfg)
		require.Error(t, err)
		require.Contains(t, err.Error(), "go-test.timeout must be non-negative")
	})

	t.Run("should return no error if go-test.timeout is zero", func(t *testing.T) {
		cfg := &Config{
			GoTestOptions: gocover.Options{
				Timeout: 0,
			},
		}
		err := Validate(cfg)
		require.NoError(t, err)
	})

	t.Run("should return no error if go-test.timeout is positive", func(t *testing.T) {
		cfg := &Config{
			GoTestOptions: gocover.Options{
				Timeout: 10,
			},
		}
		err := Validate(cfg)
		require.NoError(t, err)
	})

	t.Run("should return error if go-test.count is negative", func(t *testing.T) {
		cfg := &Config{
			GoTestOptions: gocover.Options{
				Count: -1,
			},
		}
		err := Validate(cfg)
		require.Error(t, err)
		require.Contains(t, err.Error(), "go-test.count must be non-negative")
	})

	t.Run("should return no error if go-test.count is zero", func(t *testing.T) {
		cfg := &Config{
			GoTestOptions: gocover.Options{
				Count: 0,
			},
		}
		err := Validate(cfg)
		require.NoError(t, err)
	})

	t.Run("should return no error if go-test.count is positive", func(t *testing.T) {
		cfg := &Config{
			GoTestOptions: gocover.Options{
				Count: 5,
			},
		}
		err := Validate(cfg)
		require.NoError(t, err)
	})
}

// Tests for [ValidFilenames] function.
func Test_ValidFilenames(t *testing.T) {
	t.Run("should return a copy of validFilenames", func(t *testing.T) {
		filenames := ValidFilenames()
		require.Equal(t, validFilenames, filenames)

		// Ensure that modifying the returned slice does not affect the original
		filenames[0] = "modified"
		require.NotEqual(t, validFilenames, filenames)
	})
}

// Tests for [load] function.
func Test_load(t *testing.T) {
	t.Run("should return error for empty reader", func(t *testing.T) {
		r := &bytes.Reader{}
		_, err := load(r)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrConfigFileEmpty)
	})

	t.Run("should return error for invalid YAML", func(t *testing.T) {
		r := bytes.NewReader([]byte("invalid: yaml:"))
		_, err := load(r)
		require.Error(t, err)
	})

	t.Run("should return error if validation fails", func(t *testing.T) {
		unsupportedVersion := 0
		for {
			if slices.Contains(validVersions, unsupportedVersion) {
				unsupportedVersion++
				continue
			}

			break
		}

		testConfig := fmt.Sprintf("version: %d", unsupportedVersion)

		r := bytes.NewReader([]byte(testConfig))
		_, err := load(r)
		require.Error(t, err)
	})
}
