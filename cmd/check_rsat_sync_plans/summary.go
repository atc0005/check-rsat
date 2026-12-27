// Copyright 2023 Adam Chalkley
//
// https://github.com/atc0005/check-rsat
//
// Licensed under the MIT License. See LICENSE file in the project root for
// full license information.

package main

import (
	"fmt"
	"strings"

	"github.com/atc0005/check-rsat/internal/config"
	"github.com/atc0005/check-rsat/internal/rsat"
	"github.com/atc0005/go-nagios"
)

// syncPlanSummary evaluates the collection without changing individual plan states.
func syncPlanSummary(orgs rsat.Organizations, cfg *config.Config) (string, string) {
	state := orgs.ServiceState().Label
	total := orgs.NumPlans()
	var problems []string
	if state != nagios.StateOKLabel {
		problems = append(problems, fmt.Sprintf("%d problem sync plans detected", orgs.NumProblemPlans()))
	}

	if total > 0 && cfg.WarningDisabledPercent < 100 {
		disabled := orgs.NumPlansDisabled()
		percent := 100 * float64(disabled) / float64(total)
		if percent > cfg.WarningDisabledPercent {
			if state == nagios.StateOKLabel {
				state = nagios.StateWARNINGLabel
			}
			problems = append(problems, fmt.Sprintf(
				"%d of %d sync plans disabled (over %g%%)",
				disabled, total, cfg.WarningDisabledPercent,
			))
		}
	}

	summary := "No sync plans with non-OK status detected"
	if len(problems) > 0 {
		summary = strings.Join(problems, ", ")
	}
	return state, fmt.Sprintf("%s for %s (evaluated %d orgs, %d sync plans)",
		summary, cfg.Server, orgs.NumOrgs(), total)
}

// setPluginOutput is a helper function used to set plugin output and state
// values.
func setPluginOutput(
	stateLabel string,
	message string,
	extendedMessage string,
	err error,
	orgs rsat.Organizations,
	cfg *config.Config,
	plugin *nagios.Plugin,
) {
	if err != nil {
		plugin.AddError(err)
	}

	plugin.ExitStatusCode = nagios.StateLabelToExitCode(stateLabel)

	plugin.ServiceOutput = fmt.Sprintf(
		"%s: %s",
		strings.ToUpper(stateLabel),
		message,
	)

	if cfg != nil {
		setLongServiceOutput(extendedMessage, orgs, cfg, plugin)
	}

}

func setLongServiceOutput(report string, _ rsat.Organizations, cfg *config.Config, plugin *nagios.Plugin) {
	var output strings.Builder

	// If provided, put the report content first.
	if report != "" {
		_, _ = fmt.Fprintf(
			&output,
			"%s%s",
			report,
			nagios.CheckOutputEOL,
		)
	}

	if cfg.ShowVerbose {
		_, _ = fmt.Fprintf(&output, "%s", nagios.CheckOutputEOL)

		_, _ = fmt.Fprintf(
			&output,
			"%s------%s%s",
			nagios.CheckOutputEOL,
			nagios.CheckOutputEOL,
			nagios.CheckOutputEOL,
		)

		_, _ = fmt.Fprintf(
			&output,
			"Configuration settings: %s%s",
			nagios.CheckOutputEOL,
			nagios.CheckOutputEOL,
		)

		_, _ = fmt.Fprintf(
			&output,
			"* Server: %v%s",
			cfg.Server,
			nagios.CheckOutputEOL,
		)

		_, _ = fmt.Fprintf(
			&output,
			"* Port: %v%s",
			cfg.TCPPort,
			nagios.CheckOutputEOL,
		)

		_, _ = fmt.Fprintf(
			&output,
			"* Username: %v%s",
			cfg.Username,
			nagios.CheckOutputEOL,
		)

		_, _ = fmt.Fprintf(
			&output,
			"* NetworkType: %v%s",
			cfg.NetworkType,
			nagios.CheckOutputEOL,
		)

		_, _ = fmt.Fprintf(
			&output,
			"* Timeout: %v%s",
			cfg.Timeout(),
			nagios.CheckOutputEOL,
		)

		_, _ = fmt.Fprintf(
			&output,
			"* UserAgent: %v%s",
			cfg.UserAgent(),
			nagios.CheckOutputEOL,
		)
	}

	plugin.LongServiceOutput = output.String()
}
