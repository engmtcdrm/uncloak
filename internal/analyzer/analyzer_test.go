package analyzer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/engmtcdrm/uncloak/internal/config"
	"github.com/engmtcdrm/uncloak/internal/gitdiff"
	"github.com/engmtcdrm/uncloak/internal/gocover"
	"github.com/engmtcdrm/uncloak/internal/styles"
	"github.com/engmtcdrm/uncloak/internal/task"
	"github.com/engmtcdrm/uncloak/internal/testing/testfiles"
	"github.com/engmtcdrm/uncloak/internal/testing/testgit"
	"github.com/engmtcdrm/uncloak/internal/testing/testrepo"
	"github.com/engmtcdrm/uncloak/internal/testing/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const doesNotExist = "does-not-exist"

// Tests for [NewCodeCoverage] function.
func Test_NewCodeCoverage(t *testing.T) {
	cfg := config.DefaultConfig
	cfg.GitDiffOptions.TargetRef = testgit.MainBranchName
	testutils.SetStdout(t)

	t.Run("should return a report without error", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)

		report, err := NewCodeCoverage(&cfg)
		require.NoError(t, err)
		require.NotNil(t, report)
	})

	t.Run("should return a report without error when debug is true", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)

		cfg := config.DefaultConfig
		cfg.Debug = true
		cfg.GitDiffOptions.TargetRef = testgit.MainBranchName
		report, err := NewCodeCoverage(&cfg)
		require.NoError(t, err)
		require.NotNil(t, report)
	})

	t.Run("should return an error if repository is not a git repository", func(t *testing.T) {
		t.Chdir(t.TempDir())

		report, err := NewCodeCoverage(&cfg)
		require.Error(t, err)
		require.Empty(t, report)
	})

	t.Run("should return no error if there are no new lines from git diff", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)

		cfg := config.DefaultConfig
		cfg.GitDiffOptions.TargetRef = testrepo.NewBranchName

		report, err := NewCodeCoverage(&cfg)
		require.NoError(t, err)
		require.NotNil(t, report)
		require.Zero(t, report.TotalNewLines())
	})

	t.Run("should return an error when coverage is below threshold", func(t *testing.T) {
		tempDir, _ := testrepo.InitWithFileCopy(t.Context(), t)
		rmTestFile := filepath.Join(tempDir, "magic_100_test.go")
		err := os.Remove(rmTestFile)
		require.NoError(t, err)

		report, err := NewCodeCoverage(&cfg)
		require.Error(t, err)
		require.NotNil(t, report)
	})

	t.Run("should return no error when none of the new lines are part of the coverage profile", func(t *testing.T) {
		repoPath := testgit.GetTestRepoPath(t.Context(), t)
		tempDir, _ := testrepo.Init(t.Context(), t)

		testfiles.CopyDir(t, repoPath, tempDir)
		testgit.AddCommit(t.Context(), t, "Add more files")

		readmePath := filepath.Join(tempDir, "README.md")
		testfiles.CreateFile(t, readmePath, "# Test README\nThis is a test README file.")
		testgit.CreateBranch(t.Context(), t, testrepo.NewBranchName)
		testgit.AddCommit(t.Context(), t, "Updated README.md")

		report, err := NewCodeCoverage(&cfg)
		require.NoError(t, err)
		require.NotNil(t, report)
	})
}

// Tests for [analyzeCoverage] function.
func Test_analyzeCoverage(t *testing.T) {
	cfg := config.DefaultConfig
	cfg.GitDiffOptions.TargetRef = testgit.MainBranchName

	t.Run("should return a report with files", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)

		profile, diff, err := processFiles(&cfg)
		require.NoError(t, err)

		report := NewReport(cfg.CoverageThreshold, profile, diff)
		require.NotNil(t, report)

		report, err = analyzeCoverage(report, &cfg)
		require.NoError(t, err)
		require.NotNil(t, report)
		require.NotEmpty(t, report.GitDiffResults.Files())
	})

	t.Run("should return a report with excluded files", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)

		cfg := config.DefaultConfig
		cfg.GitDiffOptions.TargetRef = testgit.MainBranchName
		cfg.Exclusions = []string{"utils/utils.go"}

		profile, diff, err := processFiles(&cfg)
		require.NoError(t, err)

		report := NewReport(cfg.CoverageThreshold, profile, diff)
		require.NotNil(t, report)

		report, err = analyzeCoverage(report, &cfg)
		require.NoError(t, err)
		require.NotNil(t, report)
		require.NotEmpty(t, report.GitDiffResults.Files())
	})

	t.Run("should return an error from analyzeFileCoverage when file permissions are restricted", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Skipping test on Windows due to file permission limitations")
		}

		tempDir, _ := testrepo.InitWithFileCopy(t.Context(), t)

		profile, diff, err := processFiles(&cfg)
		require.NoError(t, err)

		report := NewReport(cfg.CoverageThreshold, profile, diff)
		require.NotNil(t, report)

		err = os.Chmod(tempDir, 0000)
		require.NoError(t, err, "Failed to change file permissions")
		t.Cleanup(func() {
			_ = os.Chmod(tempDir, 0755)
		})

		_, err = analyzeCoverage(report, &cfg)
		require.Error(t, err)
	})
}

// Tests for [analyzeFileCoverage] function.
func Test_analyzeFileCoverage(t *testing.T) {
	cfg := config.DefaultConfig
	cfg.GitDiffOptions.TargetRef = testgit.MainBranchName

	t.Run("should return a file report without error", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)

		profile, diff, err := processFiles(&cfg)
		require.NoError(t, err)

		report := NewReport(cfg.CoverageThreshold, profile, diff)
		require.NotNil(t, report)

		files := report.GitDiffResults.Files()
		require.NotEmpty(t, files)

		fileReport, err := analyzeFileCoverage(report, files[0])
		require.NoError(t, err)
		require.NotNil(t, fileReport)
		require.NotEmpty(t, fileReport.CoveredNewLines)
		require.Empty(t, fileReport.UncoveredNewLines)
	})

	t.Run("should return an error if NewFileReport fails", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Skipping test on Windows due to file permission limitations")
		}

		tempDir, _ := testrepo.InitWithFileCopy(t.Context(), t)

		profile, diff, err := processFiles(&cfg)
		require.NoError(t, err)

		report := NewReport(cfg.CoverageThreshold, profile, diff)
		require.NotNil(t, report)

		err = os.Chmod(tempDir, 0000)
		require.NoError(t, err, "Failed to change file permissions")
		t.Cleanup(func() {
			_ = os.Chmod(tempDir, 0755)
		})

		files := report.GitDiffResults.Files()
		require.NotEmpty(t, files)

		// Passing an invalid file path to trigger an error in NewFileReport
		_, err = analyzeFileCoverage(report, files[0])
		require.Error(t, err)
	})

	t.Run("should continue processing if func name is not found", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)

		profile, diff, err := processFiles(&cfg)
		require.NoError(t, err)

		report := NewReport(cfg.CoverageThreshold, profile, diff)
		require.NotNil(t, report)

		files := report.GitDiffResults.Files()
		require.NotEmpty(t, files)

		// Add some dummy lines that do not belong to any function
		report.GitDiffResults.NewLines[files[0]][999] = true
		report.CoverageProfile.CoveredLines[files[0]][999] = true

		// Simulate a scenario where the function name is not found
		fileReport, err := analyzeFileCoverage(report, files[0])
		require.NoError(t, err)
		require.NotNil(t, fileReport)
	})

	t.Run("should count unmatched and anonymous-function lines in file totals", func(t *testing.T) {
		const fileName = "sample.go"
		const fileContent = `
package sample

var handler = func() {
	panic("uncovered")
}
`

		rootDir := t.TempDir()
		filePath := filepath.Join(rootDir, "sample.go")
		err := os.WriteFile(filePath, []byte(fileContent), 0644)
		require.NoError(t, err)

		testutils.SetStdout(t)

		report := NewReport(80, &gocover.Profile{
			CoveredLines: map[string]map[int]bool{
				fileName: {1: false, 4: false},
			},
		}, &gitdiff.Results{
			RootDir: rootDir,
			NewLines: map[string]map[int]bool{
				fileName: {1: true, 4: true},
			},
		})

		fileReport, err := analyzeFileCoverage(report, fileName)
		require.NoError(t, err)
		require.Equal(t, []int{1, 4}, fileReport.UncoveredNewLines)
		require.Len(t, fileReport.FuncUncoveredNewLines, 1)
		require.Equal(t, []int{4}, fileReport.FuncUncoveredNewLines[fileReport.ASTFile.LineFunctionName(4)])
		require.Equal(t, 2, fileReport.TotalNewLines())
	})
}

// Tests for [filterFiles] function.
func Test_filterFiles(t *testing.T) {
	files := []string{"file1.go", "file2.go", "file3.go"}

	t.Run("should return all files if no exclusions are provided", func(t *testing.T) {
		cfg := config.DefaultConfig

		filteredFiles := filterFiles(&cfg, files)
		require.Equal(t, files, filteredFiles)
	})

	t.Run("should return filtered files if exclusions are provided", func(t *testing.T) {
		cfg := config.DefaultConfig
		cfg.Exclusions = []string{"file2.go"}
		expectedFiles := []string{"file1.go", "file3.go"}

		filteredFiles := filterFiles(&cfg, files)
		require.Equal(t, expectedFiles, filteredFiles)
	})
}

// Tests for [printCommands] function.
func Test_printCommands(t *testing.T) {
	t.Run("should not print anything if both coverageProfile and diffResults are nil", func(t *testing.T) {
		stdoutFile := testutils.SetStdout(t)

		printCommands(nil, nil)

		output, err := os.ReadFile(stdoutFile.Name())
		require.NoError(t, err)
		require.Empty(t, string(output))
	})

	t.Run("should print coverageProfile command if diffResults is nil", func(t *testing.T) {
		stdoutFile := testutils.SetStdout(t)

		coverageProfile := gocover.NewProfile("go test -coverprofile=coverage.out", []byte{})
		printCommands(coverageProfile, nil)

		output, err := os.ReadFile(stdoutFile.Name())
		require.NoError(t, err)
		require.Contains(t, string(output), coverageProfile.Command)
	})

	t.Run("should print diffResults command if coverageProfile is nil", func(t *testing.T) {
		stdoutFile := testutils.SetStdout(t)

		diffResults, err := gitdiff.NewResults(t.Context(), "git diff --name-only")
		require.NoError(t, err)

		printCommands(nil, diffResults)

		output, err := os.ReadFile(stdoutFile.Name())
		require.NoError(t, err)
		require.Contains(t, string(output), diffResults.Command)
	})

	t.Run("should print both coverageProfile and diffResults commands if both are provided", func(t *testing.T) {
		stdoutFile := testutils.SetStdout(t)

		coverageProfile := gocover.NewProfile("go test -coverprofile=coverage.out", []byte{})
		diffResults, err := gitdiff.NewResults(t.Context(), "git diff --name-only")
		require.NoError(t, err)

		printCommands(coverageProfile, diffResults)

		output, err := os.ReadFile(stdoutFile.Name())
		require.NoError(t, err)
		require.Contains(t, string(output), coverageProfile.Command)
		require.Contains(t, string(output), diffResults.Command)
	})
}

// Tests for [processFiles] function.
func Test_processFiles(t *testing.T) {
	cfg := config.DefaultConfig
	cfg.GitDiffOptions.TargetRef = testgit.MainBranchName

	t.Run("should return a profile and diff without error", func(t *testing.T) {
		_, stdoutFile := testrepo.InitWithFileCopy(t.Context(), t)

		profile, diff, err := processFiles(&cfg)
		require.NoError(t, err)
		require.NotNil(t, profile)
		require.NotNil(t, diff)

		output := testfiles.ReadFileWithANSIStrip(t, stdoutFile.Name())

		assert.Contains(t, output, styles.CheckmarkChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.CrossChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.ExclamationChar, "Captured output:\n%s", output)
	})

	t.Run("should return error if repository is not a git repository", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)

		stdoutFile := testutils.SetStdout(t)

		profile, diff, err := processFiles(&cfg)
		require.Error(t, err)
		require.NotErrorAs(t, err, &taskCanceledError{})
		require.Nil(t, profile)
		require.Nil(t, diff)

		output := testfiles.ReadFileWithANSIStrip(t, stdoutFile.Name())
		assert.NotContains(t, output, styles.CheckmarkChar, "Captured output:\n%s", output)
		assert.Contains(t, output, styles.CrossChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.ExclamationChar, "Captured output:\n%s", output)
	})

	t.Run("should print debug output if git diff fails before coverage starts", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)

		cfg := config.DefaultConfig
		cfg.Debug = true
		cfg.GitDiffOptions.TargetRef = testgit.MainBranchName

		stdoutFile := testutils.SetStdout(t)

		profile, diff, err := processFiles(&cfg)
		require.Error(t, err)
		require.NotErrorAs(t, err, &taskCanceledError{})
		require.Nil(t, profile)
		require.Nil(t, diff)

		output := testfiles.ReadFileWithANSIStrip(t, stdoutFile.Name())
		assert.Contains(t, output, styles.CrossChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.CheckmarkChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.ExclamationChar, "Captured output:\n%s", output)
		assert.NotEmpty(t, output)
	})

	t.Run("should return error if coverage output cannot be created", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Skipping test on Windows due to permission issues with temp directories.")
		}

		_, stdoutFile := testrepo.InitWithFileCopy(t.Context(), t)

		tempDir := t.TempDir() + doesNotExist
		t.Setenv("TMPDIR", tempDir)

		cfg := config.DefaultConfig
		cfg.Debug = true
		cfg.GitDiffOptions.TargetRef = testgit.MainBranchName

		profile, diff, err := processFiles(&cfg)
		require.Error(t, err)
		require.NotErrorAs(t, err, &taskCanceledError{})
		require.Nil(t, profile)
		require.Nil(t, diff)

		output := testfiles.ReadFileWithANSIStrip(t, stdoutFile.Name())
		assert.Contains(t, output, styles.CheckmarkChar, "Captured output:\n%s", output)
		assert.Contains(t, output, styles.CrossChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.ExclamationChar, "Captured output:\n%s", output)
		assert.Contains(t, output, "Git diff analysis command that ran:", "Captured output:\n%s", output)
		assert.NotContains(t, output, "Go test coverage analysis command that ran:", "Captured output:\n%s", output)
	})

	t.Run("should return early if there are only unrelated changes", func(t *testing.T) {
		repoDir, _ := testrepo.InitWithFileCopy(t.Context(), t)
		testfiles.CreateFile(t, filepath.Join(repoDir, "README.md"), "changed\n")

		cfg := config.DefaultConfig
		cfg.GitDiffOptions.TargetRef = testrepo.NewBranchName
		profile, diff, err := processFiles(&cfg)

		require.NoError(t, err)
		require.Nil(t, profile)
		require.Nil(t, diff)
	})

	for _, filename := range config.ValidFilenames() {
		t.Run(fmt.Sprintf("should process files when change is made to config file %s", filename), func(t *testing.T) {
			repoDir, _ := testrepo.InitWithFileCopy(t.Context(), t)
			testfiles.CreateFile(t, filepath.Join(repoDir, filename), "version: 0\ncoverage-threshold: 75\n")
			testgit.RunGit(t.Context(), t, []string{"add", "--", filename}, repoDir)

			cfg := config.DefaultConfig
			cfg.GitDiffOptions.TargetRef = testrepo.NewBranchName
			profile, diff, err := processFiles(&cfg)

			require.NoError(t, err)
			require.NotNil(t, profile)
			require.NotEmpty(t, profile.Command)
			require.NotNil(t, diff)
			require.Empty(t, diff.Files())
			require.Empty(t, cfg.GitDiffOptions.AdditionalFileFilters)
		})
	}
}

// Tests for [runTaskGitDiff] function.
//
//nolint:dupl
func Test_runTaskGitDiff(t *testing.T) {
	runTask := func(ctx context.Context, t *testing.T, stdoutFile *os.File) (*gitdiff.Results, error) {
		t.Helper()

		defaultConfig := config.DefaultConfig
		defaultConfig.GitDiffOptions.TargetRef = testgit.MainBranchName
		tm := task.NewManager()
		tm.Out = stdoutFile
		tm.Start()

		diffResults, err := runTaskGitDiff(ctx, tm, defaultConfig.GitDiffOptions)
		require.NotEmpty(t, tm.Tasks)
		assert.Len(t, tm.Tasks, 1)

		tm.Finish()

		return diffResults, err
	}

	t.Run("should return diff results without error", func(t *testing.T) {
		_, stdoutFile := testrepo.InitWithFileCopy(t.Context(), t)

		diffResults, err := runTask(t.Context(), t, stdoutFile)
		require.NoError(t, err)
		require.NotNil(t, diffResults)

		output := testfiles.ReadFileWithANSIStrip(t, stdoutFile.Name())

		assert.Contains(t, output, styles.CheckmarkChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.CrossChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.ExclamationChar, "Captured output:\n%s", output)
	})

	t.Run("should return error if repository is not a git repository", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)

		stdoutFile := testutils.SetStdout(t)

		diffResults, err := runTask(t.Context(), t, stdoutFile)
		require.Error(t, err)
		require.Nil(t, diffResults)

		output := testfiles.ReadFileWithANSIStrip(t, stdoutFile.Name())

		assert.Contains(t, output, styles.CrossChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.CheckmarkChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.ExclamationChar, "Captured output:\n%s", output)
	})

	t.Run("should return error with warning if context is canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())

		_, stdoutFile := testrepo.InitWithFileCopy(t.Context(), t)

		cancel() // Cancel the context immediately to simulate a canceled operation.

		diffResults, err := runTask(ctx, t, stdoutFile)
		require.Error(t, err)
		require.ErrorAs(t, err, &taskCanceledError{})
		require.Nil(t, diffResults)

		output := testfiles.ReadFileWithANSIStrip(t, stdoutFile.Name())

		assert.Contains(t, output, styles.ExclamationChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.CheckmarkChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.CrossChar, "Captured output:\n%s", output)
	})
}

// Tests for [runTaskGoCoverage] function.
//
//nolint:dupl
func Test_runTaskGoCoverage(t *testing.T) {
	runTask := func(ctx context.Context, t *testing.T, stdoutFile *os.File, cfg *config.Config) (*gocover.Profile, error) {
		t.Helper()

		var defaultConfig config.Config
		if cfg == nil {
			defaultConfig = config.DefaultConfig
		} else {
			defaultConfig = *cfg
		}

		// defaultConfig is already set above based on cfg
		tm := task.NewManager()
		tm.Out = stdoutFile
		tm.Start()

		profile, err := runTaskGoCoverage(ctx, tm, defaultConfig.CoverageFile, &defaultConfig.GoTestOptions)
		require.NotEmpty(t, tm.Tasks)
		assert.Len(t, tm.Tasks, 1)

		tm.Finish()

		return profile, err
	}

	t.Run("should return coverage profile without error", func(t *testing.T) {
		_, stdoutFile := testrepo.InitWithFileCopy(t.Context(), t)

		profile, err := runTask(t.Context(), t, stdoutFile, nil)
		require.NoError(t, err)
		require.NotNil(t, profile)

		output := testfiles.ReadFileWithANSIStrip(t, stdoutFile.Name())

		assert.Contains(t, output, styles.CheckmarkChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.CrossChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.ExclamationChar, "Captured output:\n%s", output)
	})

	t.Run("should return error if threshold is not met", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)

		stdoutFile := testutils.SetStdout(t)

		profile, err := runTask(t.Context(), t, stdoutFile, nil)
		require.Error(t, err)
		require.Nil(t, profile)

		output := testfiles.ReadFileWithANSIStrip(t, stdoutFile.Name())

		assert.Contains(t, output, styles.CrossChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.CheckmarkChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.ExclamationChar, "Captured output:\n%s", output)
	})

	t.Run("should return error with warning if context is canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())

		_, stdoutFile := testrepo.InitWithFileCopy(t.Context(), t)

		cancel() // Cancel the context immediately to simulate a canceled operation.

		profile, err := runTask(ctx, t, stdoutFile, nil)
		require.Error(t, err)
		require.ErrorAs(t, err, &taskCanceledError{})
		require.Nil(t, profile)

		output := testfiles.ReadFileWithANSIStrip(t, stdoutFile.Name())

		assert.Contains(t, output, styles.ExclamationChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.CheckmarkChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.CrossChar, "Captured output:\n%s", output)
	})

	t.Run("should return no error when code has no lines to test", func(t *testing.T) {
		tempDir, stdoutFile := testrepo.InitWithFileCopy(t.Context(), t)
		tempFile := filepath.Join(tempDir, "coverage.out")
		coverageData := "mode: set"

		testfiles.CreateFile(t, tempFile, coverageData)

		t.Chdir(tempDir)

		cfg := config.DefaultConfig
		cfg.CoverageFile = "coverage.out"

		profile, err := runTask(t.Context(), t, stdoutFile, &cfg)
		require.NoError(t, err)
		require.NotNil(t, profile)
		require.Empty(t, profile.CoveredLines, 0)
		require.Empty(t, profile.Lines, 0)

		output := testfiles.ReadFileWithANSIStrip(t, stdoutFile.Name())

		assert.Contains(t, output, styles.CheckmarkChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.CrossChar, "Captured output:\n%s", output)
		assert.NotContains(t, output, styles.ExclamationChar, "Captured output:\n%s", output)
	})
}
