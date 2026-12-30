package cmd

import (
	"errors"
	"fmt"

	"github.com/engmtcdrm/uncloak/internal/analyzer"
	"github.com/engmtcdrm/uncloak/internal/config"
	"github.com/engmtcdrm/uncloak/internal/config/validate"
	"github.com/engmtcdrm/uncloak/internal/header"
	"github.com/engmtcdrm/uncloak/internal/styles"
	"github.com/spf13/cobra"
)

const floatFormat = "%.2f%%"

type cmd struct {
	coverageThreshold float64
	coverageFile      string
	debug             bool
	gitTargetRef      string
	linesOnly         bool
	verbose           bool
	outputFile        string
	summaryFile       string
}

// Run executes the command with the provided Cobra command and arguments. It
// handles loading the configuration, validating it, running the code coverage
// analysis, and outputting the results.
func (c *cmd) Run(cmd *cobra.Command, _ []string) error {
	header.PrintHeader()

	cfg, err := c.loadConfig(cmd)
	if err != nil {
		return err
	}

	report, err := analyzer.NewCodeCoverage(cfg)
	if err != nil && !errors.Is(err, analyzer.ErrBelowThreshold) {
		return err
	}

	if err := outputSummary(report, c.summaryFile, cfg.CoverageThreshold); err != nil {
		return err
	}

	if c.verbose {
		if len(report.GoCoverageReport.RawTestOutput) > 0 {
			fmt.Printf("%s\n\n", styles.LightGreen("Go Test Output:"))
			fmt.Println(string(report.GoCoverageReport.RawTestOutput))
		}
	}

	if err := outputUncoveredLines(report, c.outputFile, c.linesOnly); err != nil {
		return err
	}

	if err != nil {
		return newCoverageThresholdError(report.CoveragePercent(), cfg.CoverageThreshold)
	}

	fmt.Printf("New code coverage %s is equal to or above the minimum required %s\n",
		styles.Greenf(floatFormat, report.CoveragePercent()),
		styles.Greenf(floatFormat, cfg.CoverageThreshold),
	)

	return nil
}

// ValidateFlags checks that the required flags are set and returns an error if
// any validations fail.
func (c *cmd) ValidateFlags(cmd *cobra.Command, _ []string) error {
	if !cmd.Flags().Changed(targetRefFlagName) || c.gitTargetRef == "" {
		return errGitTargetRef
	}

	if cmd.Flags().Changed(coverageThresholdFlagName) {
		err := validate.CoverageThreshold(c.coverageThreshold)
		if err != nil {
			return fmt.Errorf("%w: %w", errCoverageThreshold, err)
		}
	}

	return nil
}

// loadConfig loads the configuration file, if available, and applies any
// command-line flags that were set. It validates the configuration and outputs
// it if debug mode is enabled.
func (c *cmd) loadConfig(cmd *cobra.Command) (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		if cfg != nil && cfg.Path != "" {
			fmt.Printf("%s Failed to load configuration file %s\n\n",
				styles.Cross,
				styles.RedBold(cfg.Path),
			)
		}

		return nil, err
	}

	if cfg.Path != "" {
		fmt.Printf("%s Loaded configuration file %s\n",
			styles.Checkmark,
			styles.GreenBold(cfg.Path),
		)
	}

	c.handleFlags(cfg, cmd)

	// Validate the configuration after merging flags into it.
	if err := config.Validate(cfg); err != nil {
		fmt.Printf("%s Failed to validate configuration after merging flags into configuration\n\n",
			styles.Cross,
		)

		return nil, err
	}

	if err := outputConfig(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// handleFlags updates the configuration based on the command-line flags that
// were set.
func (c *cmd) handleFlags(cfg *config.Config, cmd *cobra.Command) {
	if cmd.Flags().Changed(coverageFileFlagName) {
		cfg.CoverageFile = c.coverageFile
	}

	if cmd.Flags().Changed(coverageThresholdFlagName) {
		cfg.CoverageThreshold = c.coverageThreshold
	}

	if cmd.Flags().Changed(debugFlagName) {
		cfg.Debug = c.debug
	}

	if cmd.Flags().Changed(targetRefFlagName) {
		cfg.GitDiffOptions.TargetRef = c.gitTargetRef
	}
}
