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
	"testing"
	"time"

	"github.com/atc0005/check-rsat/internal/config"
	"github.com/atc0005/check-rsat/internal/rsat"

	"github.com/atc0005/go-nagios"
)

// TestEmptyClientPerfDataAndConstructedPluginProducesDefaultTimeMetric
// asserts that omitted performance data from client code produces a default
// time metric when using the Plugin constructor.
func TestEmptyClientPerfDataAndConstructedPluginProducesDefaultTimeMetric(t *testing.T) {
	t.Parallel()

	// Setup Plugin type the same way that client code using the
	// constructor would.
	plugin := nagios.NewPlugin()

	// Performance Data metrics are not emitted if we do not supply a
	// ServiceOutput value.
	plugin.ServiceOutput = "TacoTuesday"

	var outputBuffer strings.Builder

	plugin.SetOutputTarget(&outputBuffer)

	// os.Exit calls break tests
	plugin.SkipOSExit()

	// Process exit state, emit output to our output buffer.
	plugin.ReturnCheckResults()

	want := fmt.Sprintf(
		"%s | %s",
		plugin.ServiceOutput,
		"'time'=",
	)

	got := outputBuffer.String()

	if !strings.Contains(got, want) {
		t.Errorf("ERROR: Plugin output does not contain the expected time metric")
		t.Errorf("\nwant %q\ngot %q", want, got)
	} else {
		t.Logf("OK: Emitted performance data contains the expected time metric.")
	}
}

func TestDisabledSyncPlanThreshold(t *testing.T) {
	t.Parallel()

	on := rsat.SyncPlan{Enabled: true, NextSync: rsat.SyncTime(time.Now().Add(24 * time.Hour))}
	off := rsat.SyncPlan{}
	stuck := rsat.SyncPlan{Enabled: true}
	plans := func(groups ...rsat.SyncPlans) rsat.Organizations {
		var orgs rsat.Organizations
		for _, group := range groups {
			orgs = append(orgs, rsat.Organization{SyncPlans: group})
		}
		return orgs
	}
	mixed := plans(rsat.SyncPlans{off}, rsat.SyncPlans{on, on, on})
	for _, tc := range []struct {
		name        string
		orgs        rsat.Organizations
		limit       float64
		wantState   string
		wantSummary string
	}{
		{"empty", nil, 0, nagios.StateOKLabel, "No sync plans"},
		{"all disabled by default", plans(rsat.SyncPlans{off}), 100, nagios.StateOKLabel, "No sync plans"},
		{"exact limit across organizations", mixed, 25, nagios.StateOKLabel, "No sync plans"},
		{"fractional limit", mixed, 24.9, nagios.StateWARNINGLabel, "1 of 4 sync plans disabled (over 24.9%)"},
		{"any disabled", mixed, 0, nagios.StateWARNINGLabel, "1 of 4 sync plans disabled"},
		{"stuck only", plans(rsat.SyncPlans{stuck}), 0, nagios.StateWARNINGLabel, "1 problem sync plans detected"},
		{"both warnings", plans(rsat.SyncPlans{off, stuck}), 25, nagios.StateWARNINGLabel,
			"1 problem sync plans detected, 1 of 2 sync plans disabled (over 25%)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := &config.Config{WarningDisabledPercent: tc.limit}
			state, summary := syncPlanSummary(tc.orgs, cfg)
			if state != tc.wantState || !strings.HasPrefix(summary, tc.wantSummary) {
				t.Errorf("got %s %q, want %s starting with %q", state, summary, tc.wantState, tc.wantSummary)
			}
		})
	}
}
