package gitdiff

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/engmtcdrm/uncloak/internal/testing/testfiles"
	"github.com/engmtcdrm/uncloak/internal/testing/testgit"
	"github.com/engmtcdrm/uncloak/internal/testing/testrepo"
	"github.com/engmtcdrm/uncloak/internal/testing/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Tests for [Run] function.
func Test_Run(t *testing.T) {
	t.Run("should return results with valid options", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)
		opts := Options{TargetRef: testgit.MainBranchName}

		results, err := Run(t.Context(), opts)
		require.NoError(t, err)
		require.NotNil(t, results)
	})

	t.Run("should return error when opts has no target ref set", func(t *testing.T) {
		expectedErr := NewInvalidRefError("", true)

		_, _ = testrepo.InitWithFileCopy(t.Context(), t)
		results, err := Run(t.Context(), Options{})
		require.Error(t, err)
		require.ErrorAs(t, err, &expectedErr)
		require.Nil(t, results)
	})

	t.Run("should return error when current directory is not a git repository", func(t *testing.T) {
		t.Chdir(t.TempDir())
		opts := Options{}

		results, err := Run(t.Context(), opts)
		require.Error(t, err)
		require.Nil(t, results)
	})

	t.Run("should return error when there is no parent branch", func(t *testing.T) {
		tempDir, _ := testrepo.Init(t.Context(), t)
		t.Chdir(tempDir)
		opts := Options{}

		results, err := Run(t.Context(), opts)
		require.Error(t, err)
		require.Nil(t, results)
	})

	t.Run("should not return error if git is in a detached HEAD state", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)
		cmd := exec.CommandContext(t.Context(), "git", "checkout", "--detach", "HEAD")
		require.NoError(t, cmd.Run())

		opts := Options{TargetRef: testgit.MainBranchName}

		results, err := Run(t.Context(), opts)
		require.NoError(t, err)
		require.NotNil(t, results)
	})
}

// Tests for [cmdArgsToString] function.
func Test_cmdArgsToString(t *testing.T) {
	t.Run("should return an empty string for no arguments", func(t *testing.T) {
		result := cmdArgsToString([]string{})
		require.Empty(t, result)
	})

	t.Run("should return a space-separated string for multiple arguments", func(t *testing.T) {
		expected := "git diff --cached"
		result := cmdArgsToString([]string{"git", "diff", "--cached"})
		require.Equal(t, expected, result)
	})

	t.Run("should quote all pathspecs", func(t *testing.T) {
		expected := "git diff main -- '*.go' '.uncloak.yml'"
		result := cmdArgsToString([]string{"git", "diff", "main", "--", "*.go", ".uncloak.yml"})
		require.Equal(t, expected, result)
	})
}

// Tests for [parseHunkHeader] function.
func Test_parseHunkHeader(t *testing.T) {
	t.Run("valid hunk header", func(t *testing.T) {
		line := "@@ -1,5 +1,6 @@"
		plusStartLine := 1

		newPlusStartLine, isHunkHeader := parseHunkHeader(line, plusStartLine)
		require.True(t, isHunkHeader)
		require.Equal(t, 1, newPlusStartLine)
	})

	t.Run("invalid hunk header", func(t *testing.T) {
		line := "This is not a hunk header"
		plusStartLine := 1

		newPlusStartLine, isHunkHeader := parseHunkHeader(line, plusStartLine)
		require.False(t, isHunkHeader)
		require.Equal(t, plusStartLine, newPlusStartLine)
	})
}

// Tests for [parser.parseGitDiffData] function.
func Test_parser_parseGitDiffData(t *testing.T) {
	p := &parser{}
	diffData := `diff --git a/internal/gitdiff/parser.go b/internal/gitdiff/parser.go
new file mode 100644
index 0000000..6d36618
--- /dev/null
+++ b/internal/gitdiff/parser.go
@@ -0,0 +1,2 @@
+This is a new line
+This is another existing line`

	t.Run("Should return error if scanner encounters an error", func(t *testing.T) {
		r := &testutils.ErrorReader{}
		results, err := p.parseGitDiffData(t.Context(), r)
		require.Error(t, err)
		require.Nil(t, results)
	})

	t.Run("should return nil results for empty input", func(t *testing.T) {
		r := &testutils.EmptyReader{}
		results, err := p.parseGitDiffData(t.Context(), r)
		require.NoError(t, err)
		require.Nil(t, results)
	})

	t.Run("should parse valid git diff data", func(t *testing.T) {
		r := strings.NewReader(diffData)
		results, err := p.parseGitDiffData(t.Context(), r)
		require.NoError(t, err)
		require.NotNil(t, results)
		assert.Len(t, results.Files(), 1)
		assert.Equal(t, map[int]bool{1: true, 2: true}, results.NewLines["internal/gitdiff/parser.go"])
	})

	t.Run("should return error if parseLines fails", func(t *testing.T) {
		t.Chdir(t.TempDir())

		r := strings.NewReader(diffData)
		results, err := p.parseGitDiffData(t.Context(), r)
		require.Error(t, err)
		require.Nil(t, results)
	})
}

// Tests for [parser.parseLines] function.
func Test_parser_parseLines(t *testing.T) {
	p := &parser{}

	t.Run("should correctly identify new lines on new files", func(t *testing.T) {
		lines := []string{
			"diff --git a/internal/gitdiff/parser.go b/internal/gitdiff/parser.go",
			"new file mode 100644",
			"index 0000000..6d36618",
			"--- /dev/null",
			"+++ b/internal/gitdiff/parser.go",
			"@@ -0,0 +1,2 @@",
			"+This is a new line",
			"+This is another existing line",
			"diff --git a/internal/config/config.go b/internal/config/config.go",
			"new file mode 100644",
			"index 0000000..1111111",
			"--- /dev/null",
			"+++ b/internal/config/config.go",
			"@@ -0,0 +1,3 @@",
			"+type Config struct {}",
			"+func (c *Config) Validate() error { return nil }",
			"+func Load() (*Config, error) { return nil, nil }",
			"diff --git a/internal/analyzer/analyzer.go b/internal/analyzer/analyzer.go",
			"new file mode 100644",
			"index 0000000..2222222",
			"--- /dev/null",
			"+++ b/internal/analyzer/analyzer.go",
			"@@ -0,0 +1,4 @@",
			"+func NewCodeCoverage() {}",
			"+func analyzeCoverage() {}",
			"+func processFiles() {}",
			"+func report() {}",
		}

		results, err := p.parseLines(t.Context(), lines)
		require.NoError(t, err)
		assert.Len(t, results.Files(), 3)
		assert.Equal(t, map[int]bool{1: true, 2: true}, results.NewLines["internal/gitdiff/parser.go"])
		assert.Equal(t, map[int]bool{1: true, 2: true, 3: true}, results.NewLines["internal/config/config.go"])
		assert.Equal(t, map[int]bool{1: true, 2: true, 3: true, 4: true}, results.NewLines["internal/analyzer/analyzer.go"])
	})

	t.Run("should return error if NewResults fails", func(t *testing.T) {
		t.Chdir(t.TempDir())

		lines := []string{
			"diff --git a/internal/gitdiff/parser.go b/internal/gitdiff/parser.go",
			"new file mode 100644",
			"index 0000000..6d36618",
			"--- /dev/null",
			"+++ b/internal/gitdiff/parser.go",
			"@@ -0,0 +1,2 @@",
			"+This is a new line",
			"+This is another existing line",
		}

		results, err := p.parseLines(t.Context(), lines)
		require.Error(t, err)
		assert.Nil(t, results)
	})

	t.Run("should return correct new lines for cmd/root.go", func(t *testing.T) {
		lines := []string{
			"diff --git a/cmd/root.go b/cmd/root.go",
			"index 248d540..1e4006c 100644",
			"--- a/cmd/root.go",
			"+++ b/cmd/root.go",
			"@@ -6,6 +6,8 @@ import (",
			"",
			"        \"github.com/spf13/cobra\"",
			"",
			"+       \"github.com/engmtcdrm/go-entomb/crypt\"",
			"+",
			"        \"github.com/engmtcdrm/mellon/internal/app\"",
			"        \"github.com/engmtcdrm/mellon/internal/cli/createcmd\"",
			"        \"github.com/engmtcdrm/mellon/internal/cli/deletecmd\"",
			"@@ -35,24 +37,34 @@ func init() {",
			"        mkdir(env.Instance.SecretsPath(), constants.SecureDirMode)",
			"        secureFiles(env.Instance.AppHomeDir(), constants.SecureDirMode, constants.SecureFileMode)",
			"",
			"-       secretFiles, err := secrets.GetSecretFiles(",
			"-               env.Instance.KeyPath(),",
			"-               env.Instance.SecretsPath(),",
			"-               env.Instance.SecretExt(),",
			"-       )",
			"+       secretCrypt, err := crypt.NewCrypt(env.Instance.KeyPath(), env.Instance.SecretsPath(), false, true)",
			"        if err != nil {",
			"                fmt.Println(err)",
			"                os.Exit(1)",
			"        }",
			"+       secretCrypt.TombFileExt(env.Instance.SecretExt())",
			"+",
			"+       var secretFiles []secrets.Secret",
			"+       for _, tomb := range secretCrypt.Tombs() {",
			"+               newSecret, err := secrets.NewSecret(env.Instance.KeyPath(), tomb.Name(), tomb.Path())",
			"+               if err != nil {",
			"+                       fmt.Println(err)",
			"+                       os.Exit(1)",
			"+               }",
			"+",
			"+               secretFiles = append(secretFiles, *newSecret)",
			"+       }",
			"",
			"        rootCmd.SilenceUsage = true",
			"        rootCmd.CompletionOptions.DisableDefaultCmd = true",
			"",
			"-       rootCmd.AddCommand(createcmd.NewCommand(secretFiles))",
			"-       rootCmd.AddCommand(deletecmd.NewCommand(secretFiles))",
			"-       rootCmd.AddCommand(listcmd.NewCommand(secretFiles))",
			"-       rootCmd.AddCommand(updatecmd.NewCommand(secretFiles))",
			"-       rootCmd.AddCommand(viewcmd.NewCommand(secretFiles))",
			"+       rootCmd.AddCommand(",
			"+               createcmd.NewCommand(secretCrypt, secretFiles),",
			"+               deletecmd.NewCommand(secretFiles),",
			"+               listcmd.NewCommand(secretCrypt),",
			"+               updatecmd.NewCommand(secretFiles),",
			"+               viewcmd.NewCommand(secretCrypt),",
			"+       )",
			" }",
			"",
			" // Execute executes the root command.",
		}

		expectedLines := map[string]map[int]bool{
			"cmd/root.go": {
				9:  true,
				10: true,
				40: true,
				45: true,
				46: true,
				47: true,
				48: true,
				49: true,
				50: true,
				51: true,
				52: true,
				53: true,
				54: true,
				55: true,
				56: true,
				61: true,
				62: true,
				63: true,
				64: true,
				65: true,
				66: true,
				67: true,
			},
		}

		results, err := p.parseLines(t.Context(), lines)
		require.NoError(t, err)
		require.Equal(t, expectedLines, results.NewLines)
	})
}

// Tests for [parser.runAndParseGitDiff] function.
func Test_parser_runAndParseGitDiff(t *testing.T) {
	p := &parser{}

	t.Run("should return error if current directory is not a git repository", func(t *testing.T) {
		t.Chdir(t.TempDir())
		opts := Options{}

		results, err := p.runAndParseGitDiff(t.Context(), opts)
		require.Error(t, err)
		assert.NotNil(t, results)
		assert.NotEmpty(t, results.Command)
	})

	t.Run("should return ErrNoOutput for valid git diff command with no changes", func(t *testing.T) {
		opts := Options{
			TargetRef: testgit.MainBranchName,
		}

		_, _ = testrepo.Init(t.Context(), t)

		results, err := p.runAndParseGitDiff(t.Context(), opts)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrNoOutput)
		assert.NotNil(t, results)
		assert.NotEmpty(t, results.Command)
	})

	t.Run("should return results for valid git diff command", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)
		opts := Options{TargetRef: testgit.MainBranchName}

		results, err := p.runAndParseGitDiff(t.Context(), opts)
		require.NoError(t, err)
		assert.NotNil(t, results)
	})

	t.Run("should return results for valid git diff command with debug true", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)
		opts := Options{TargetRef: testgit.MainBranchName}

		results, err := p.runAndParseGitDiff(t.Context(), opts)
		require.NoError(t, err)
		assert.NotNil(t, results)
	})

	t.Run("should only report feature lines for divergent histories", func(t *testing.T) {
		tempDir, _ := testrepo.Init(t.Context(), t)
		sharedFile := filepath.Join(tempDir, "shared.go")
		featureFile := filepath.Join(tempDir, "feature_only.go")

		testfiles.CreateFile(t, sharedFile, "package fixture\nvar Shared = 1\n")
		testgit.AddCommit(t.Context(), t, "Add shared file")

		testgit.CreateBranch(t.Context(), t, "feature")

		testgit.Checkout(t.Context(), t, testgit.MainBranchName)
		testgit.CreateBranch(t.Context(), t, "target-side")
		testgit.Checkout(t.Context(), t, "target-side")

		testfiles.CreateFile(t, sharedFile, "package fixture\nvar Shared = 2\n")
		testgit.AddCommit(t.Context(), t, "Target-only change")

		testgit.Checkout(t.Context(), t, testgit.MainBranchName)
		_ = testgit.RunGit(t.Context(), t, []string{"merge", "--no-ff", "target-side", "-m", "Merge target-only change"}, tempDir)
		testgit.Checkout(t.Context(), t, "feature")

		testfiles.CreateFile(t, featureFile, "package fixture\nvar FeatureOnly = 99\n")
		testgit.AddCommit(t.Context(), t, "Feature-only change")

		results, err := p.runAndParseGitDiff(t.Context(), Options{TargetRef: testgit.MainBranchName})
		require.NoError(t, err)
		require.NotNil(t, results)
		assert.Equal(t, []string{"feature_only.go"}, results.Files())
		assert.Equal(t, map[int]bool{1: true, 2: true}, results.NewLines["feature_only.go"])
		assert.NotContains(t, results.NewLines, "shared.go")
	})

	t.Run("should return results when go.mod is modified in new branch", func(t *testing.T) {
		tempDir, _ := testrepo.Init(t.Context(), t)
		_ = tempDir

		const goModInitContents = `module github.com/engmtcdrm/testing

go 1.26.9
`

		const goModUpdateContents = `
require github.com/engmtcdrm/go-ansi v1.0.0
`

		goModFile := filepath.Join(tempDir, "go.mod")
		testfiles.CreateFile(t, goModFile, goModInitContents)

		testgit.AddCommit(t.Context(), t, "Add go.mod")

		testgit.CreateBranch(t.Context(), t, "feature")
		testgit.Checkout(t.Context(), t, "feature")

		testfiles.AppendFile(t, goModFile, goModUpdateContents)
		testgit.AddCommit(t.Context(), t, "Update go.mod")

		opts := Options{TargetRef: testgit.MainBranchName}

		results, err := p.runAndParseGitDiff(t.Context(), opts)
		require.NoError(t, err)
		assert.NotNil(t, results)
	})

	t.Run("should return results when go.sum is modified in new branch", func(t *testing.T) {
		tempDir, _ := testrepo.Init(t.Context(), t)

		const goSumInitContents = "github.com/engmtcdrm/go-ansi v1.0.0 h1:dummyhash\n"
		const goSumUpdateContents = "github.com/engmtcdrm/go-ansi v1.0.0 h1:updatedhash\n"

		goSumFile := filepath.Join(tempDir, "go.sum")
		testfiles.CreateFile(t, goSumFile, goSumInitContents)

		testgit.AddCommit(t.Context(), t, "Add go.sum")

		testgit.CreateBranch(t.Context(), t, "feature")
		testgit.Checkout(t.Context(), t, "feature")

		testfiles.AppendFile(t, goSumFile, goSumUpdateContents)
		testgit.AddCommit(t.Context(), t, "Update go.sum")

		opts := Options{TargetRef: testgit.MainBranchName}

		results, err := p.runAndParseGitDiff(t.Context(), opts)
		require.NoError(t, err)
		assert.NotNil(t, results)
	})

	t.Run("should return results when Go test file is modified in a new branch", func(t *testing.T) {
		tempDir, _ := testrepo.Init(t.Context(), t)

		const testFileInitContents = "package main\n\nfunc TestSomething(t *testing.T) {}\n"
		const testFileUpdateContents = "package main\n\nfunc TestSomething(t *testing.T) {}\nfunc TestAnother(t *testing.T) {}\n"

		testFile := filepath.Join(tempDir, "main_test.go")
		testfiles.CreateFile(t, testFile, testFileInitContents)

		testgit.AddCommit(t.Context(), t, "Add main_test.go")

		testgit.CreateBranch(t.Context(), t, "feature")
		testgit.Checkout(t.Context(), t, "feature")

		testfiles.AppendFile(t, testFile, testFileUpdateContents)
		testgit.AddCommit(t.Context(), t, "Update main_test.go")

		opts := Options{TargetRef: testgit.MainBranchName}

		results, err := p.runAndParseGitDiff(t.Context(), opts)
		require.NoError(t, err)
		assert.NotNil(t, results)
	})
}

// Tests for [validateRefs] function.
func Test_validateRefs(t *testing.T) {
	t.Run("should return error if targetRef is invalid", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)
		targetRef := "invalid-ref"

		err := validateRefs(t.Context(), targetRef, headRef)
		require.Error(t, err)
		require.Contains(t, err.Error(), targetRef)
	})

	t.Run("should return error if headRef is invalid", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)
		targetRef := testgit.MainBranchName
		headRef := "invalid-ref"

		err := validateRefs(t.Context(), targetRef, headRef)
		require.Error(t, err)
		require.Contains(t, err.Error(), headRef)
	})

	t.Run("should return no error if targetRef and headRef are the same", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)
		targetRef := testgit.MainBranchName
		headRef := testgit.MainBranchName

		err := validateRefs(t.Context(), targetRef, headRef)
		require.NoError(t, err)
	})

	t.Run("should not return error if targetRef and headRef are different", func(t *testing.T) {
		_, _ = testrepo.InitWithFileCopy(t.Context(), t)
		targetRef := testgit.MainBranchName
		headRef := "HEAD"

		err := validateRefs(t.Context(), targetRef, headRef)
		require.NoError(t, err)
	})
}
