package gocover

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/engmtcdrm/uncloak/internal/testing/testfiles"
	"github.com/engmtcdrm/uncloak/internal/testing/testgit"
	"github.com/engmtcdrm/uncloak/internal/testing/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const doesNotExist = "does-not-exist"

// Tests for [Run] function.
func Test_Run(t *testing.T) {
	opts := &DefaultOptions

	t.Run("should return error if go list fails", func(t *testing.T) {
		t.Chdir(t.TempDir())

		_, err := Run(t.Context(), "", opts)
		require.Error(t, err)
	})

	t.Run("should return valid profile for empty filePath", func(t *testing.T) {
		tempDir := t.TempDir()
		repoPath := testgit.GetTestRepoPath(t.Context(), t)
		testfiles.CopyDir(t, repoPath, tempDir)
		t.Chdir(tempDir)

		profile, err := Run(t.Context(), "", opts)
		require.NoError(t, err)
		require.NotNil(t, profile)
	})

	t.Run("should return valid profile for nil options", func(t *testing.T) {
		tempDir := t.TempDir()
		repoPath := testgit.GetTestRepoPath(t.Context(), t)
		testfiles.CopyDir(t, repoPath, tempDir)
		t.Chdir(tempDir)

		profile, err := Run(t.Context(), "", nil)
		require.NoError(t, err)
		require.NotNil(t, profile)
	})

	t.Run("should return error if temp directory does not exist", func(t *testing.T) {
		tempDir := t.TempDir() + doesNotExist

		// On Linux and other Unix-like systems, TMPDIR is used over /tmp, so we
		// set it to a directory that does not exist. On Windows we set TMP to a
		// directory that does not exist.
		switch runtime.GOOS {
		case "windows":
			t.Setenv("TMP", tempDir)
		default:
			t.Setenv("TMPDIR", tempDir)
		}

		profile, err := Run(t.Context(), "", opts)
		require.Error(t, err)
		require.NotNil(t, profile)
		require.Empty(t, profile.Command)
		require.Empty(t, profile.RawTestOutput)
	})
}

// Tests for [parser.parseCoverageData] function.
func Test_parser_parseCoverageData(t *testing.T) {
	p := &parser{
		GoList: &GoList{
			Module: "test.com/testmodule",
		},
	}

	t.Run("should return error if scanner encounters an error", func(t *testing.T) {
		r := &testutils.ErrorReader{}
		results, err := p.parseCoverageData(r)
		require.Error(t, err)
		require.Nil(t, results)
	})

	t.Run("should return error for empty input", func(t *testing.T) {
		r := &testutils.EmptyReader{}
		results, err := p.parseCoverageData(r)
		require.Error(t, err)
		require.Nil(t, results)
		assert.ErrorIs(t, err, ErrEmptyCoverageFile)
	})

	t.Run("should return valid profile for valid input", func(t *testing.T) {
		input := `mode: set
test.com/testmodule/file1.go:10.1,20.2 1 1
test.com/testmodule/file2.go:30.3,40.4 2 0
`
		r := bytes.NewBufferString(input)
		results, err := p.parseCoverageData(r)
		require.NoError(t, err)
		require.NotNil(t, results)
		require.Equal(t, CoverModeSet, results.Mode)
		require.Len(t, results.CoveredLines, 2)
	})

	t.Run("should return no error if no lines to test", func(t *testing.T) {
		input := "mode: set"
		r := bytes.NewBufferString(input)
		results, err := p.parseCoverageData(r)
		require.NoError(t, err)
		require.NotNil(t, results)
		require.Empty(t, results.CoveredLines, 0)
		require.Empty(t, results.Lines, 0)
	})
}

// Tests for [parser.parseCoverageProfile] function.
func Test_parser_parseCoverageProfile(t *testing.T) {
	p := &parser{
		GoList: &GoList{
			Module: "test.com/testmodule",
		},
	}

	t.Run("should return error if file does not exist", func(t *testing.T) {
		results, err := p.parseCoverageProfile("nonexistent_file.txt")
		require.Error(t, err)
		require.Nil(t, results)
	})

	t.Run("should return error when coverage file is empty", func(t *testing.T) {
		tempDir := t.TempDir()
		tempFile := filepath.Join(tempDir, "coverage.out")

		tmpFile, err := os.Create(tempFile)
		require.NoError(t, err)
		require.NoError(t, tmpFile.Close())

		results, err := p.parseCoverageProfile(tempFile)
		require.Error(t, err)
		require.Nil(t, results)
		assert.ErrorIs(t, err, ErrEmptyCoverageFile)
	})

	t.Run("should return no error if no lines to test", func(t *testing.T) {
		tempDir := t.TempDir()
		tempFile := filepath.Join(tempDir, "coverage.out")
		coverageData := "mode: set"

		testfiles.CreateFile(t, tempFile, coverageData)

		results, err := p.parseCoverageProfile(tempFile)
		require.NoError(t, err)
		require.NotNil(t, results)
		require.Empty(t, results.CoveredLines, 0)
		require.Empty(t, results.Lines, 0)
	})

	t.Run("should return valid profile for valid file", func(t *testing.T) {
		tempDir := t.TempDir()
		tempFile := filepath.Join(tempDir, "coverage.out")
		// Create a temporary file with valid coverage data
		coverageData := `mode: set
test.com/testmodule/file1.go:10.1,20.2 1 1
test.com/testmodule/file2.go:30.3,40.4 2 0
`
		testfiles.CreateFile(t, tempFile, coverageData)

		results, err := p.parseCoverageProfile(tempFile)
		require.NoError(t, err)
		require.NotNil(t, results)
		require.Equal(t, CoverModeSet, results.Mode)
		require.Len(t, results.CoveredLines, 2)
	})
}

// Tests for [parser.parseLines] function.
func Test_parser_parseLines(t *testing.T) {
	p := &parser{
		GoList: &GoList{
			Module: "test.com/testmodule",
		},
	}

	t.Run("should return error if line length is 0", func(t *testing.T) {
		profile, err := p.parseLines([]string{})
		require.Error(t, err)
		require.Nil(t, profile)
	})

	t.Run("should return error if lines are invalid", func(t *testing.T) {
		lines := []string{
			"mode: set",
			"invalid line format",
		}

		profile, err := p.parseLines(lines)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidCoverageFile)
		require.ErrorIs(t, err, ErrInvalidCoverageLine)
		require.Nil(t, profile)
	})

	t.Run("should return error if Sscanf fails", func(t *testing.T) {
		lines := []string{
			"mode: set",
			"test.com/testmodule/file1.go:10.1,20.2 1 notanumber",
		}

		profile, err := p.parseLines(lines)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidCoverageFile)
		require.ErrorIs(t, err, ErrInvalidCoverageLine)
		require.Nil(t, profile)
	})

	t.Run("should return error if mode is not valid", func(t *testing.T) {
		lines := []string{
			"mode: invalid",
			"test.com/testmodule/file1.go:10.1,20.2 1 1",
		}

		profile, err := p.parseLines(lines)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidCoverageFile)
		require.ErrorIs(t, err, ErrInvalidMode)
		require.Nil(t, profile)
	})

	t.Run("should return error if mode is missing", func(t *testing.T) {
		lines := []string{
			"mode:",
			"test.com/testmodule/file1.go:10.1,20.2 1 1",
		}

		profile, err := p.parseLines(lines)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidCoverageFile)
		require.ErrorIs(t, err, ErrMissingMode)
		require.Nil(t, profile)
	})

	t.Run("should return valid profile if lines are valid", func(t *testing.T) {
		lines := []string{
			"mode: set",
			"test.com/testmodule/file1.go:10.1,20.2 1 1",
			"test.com/testmodule/file2.go:30.3,40.4 2 0",
		}

		profile, err := p.parseLines(lines)
		require.NoError(t, err)
		require.NotNil(t, profile)
		require.Equal(t, CoverModeSet, profile.Mode)
		require.Len(t, profile.CoveredLines, 2)
	})

	t.Run("should return no error if no lines to test", func(t *testing.T) {
		profile, err := p.parseLines([]string{"mode: set"})
		require.NoError(t, err)
		require.NotNil(t, profile)
		require.Empty(t, profile.CoveredLines, 0)
		require.Empty(t, profile.Lines, 0)
	})
}

// Tests for [parser.runTestCoverage] function.
func Test_parser_runTestCoverage(t *testing.T) {
	p := &parser{
		GoList: &GoList{
			Module: "test.com/testmodule",
		},
	}

	t.Run("should return error if temp directory does not exist", func(t *testing.T) {
		tempDir := t.TempDir() + doesNotExist

		// On Linux and other Unix-like systems, TMPDIR is used over /tmp, so we
		// set it to a directory that does not exist. On Windows we set TMP to a
		// directory that does not exist.
		switch runtime.GOOS {
		case "windows":
			t.Setenv("TMP", tempDir)
		default:
			t.Setenv("TMPDIR", tempDir)
		}

		filePath, err := p.runTestCoverage(t.Context())
		t.Cleanup(func() {
			os.RemoveAll(tempDir) //nolint:errcheck
		})

		require.Error(t, err)
		require.Empty(t, filePath)
	})

	t.Run("should return error if go test fails", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)

		filePath, err := p.runTestCoverage(t.Context())
		t.Cleanup(func() {
			os.RemoveAll(tempDir) //nolint:errcheck
		})

		require.Error(t, err)
		require.Empty(t, filePath)
	})

	t.Run("should return valid file path for successful test coverage run", func(t *testing.T) {
		tempDir := t.TempDir()
		repoPath := testgit.GetTestRepoPath(t.Context(), t)
		testfiles.CopyDir(t, repoPath, tempDir)

		t.Chdir(tempDir)
		filePath, err := p.runTestCoverage(t.Context())
		t.Cleanup(func() {
			os.RemoveAll(tempDir) //nolint:errcheck
		})

		require.NoError(t, err)
		require.NotEmpty(t, filePath)
	})
}
