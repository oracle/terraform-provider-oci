// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package jms

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestTaskScheduleImport(t *testing.T) {
	for _, test := range []struct {
		name, importID, fleetID, scheduleID string
		wantError                           bool
	}{
		{name: "fleet scoped", importID: "fleets/fleet-id/taskSchedules/schedule-id", fleetID: "fleet-id", scheduleID: "schedule-id"},
		{name: "legacy ID", importID: "schedule-id", scheduleID: "schedule-id"},
		{name: "missing fleet", importID: "fleets//taskSchedules/schedule-id", wantError: true},
		{name: "missing schedule", importID: "fleets/fleet-id/taskSchedules/", wantError: true},
		{name: "wrong collection", importID: "fleets/fleet-id/labels/schedule-id", wantError: true},
		{name: "extra segment", importID: "fleets/fleet-id/taskSchedules/schedule-id/extra", wantError: true},
		{name: "invalid escape", importID: "fleets/%zz/taskSchedules/schedule-id", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := JmsTaskScheduleResource()
			d := schema.TestResourceDataRaw(t, r.Schema, nil)
			d.SetId(test.importID)
			states, err := r.Importer.State(d, nil)
			if test.wantError {
				if err == nil {
					t.Fatal("expected malformed import ID to be rejected")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(states) != 1 {
				t.Fatalf("got %d imported resources, want 1", len(states))
			}
			if got := states[0].Id(); got != test.scheduleID {
				t.Errorf("schedule ID = %q, want %q", got, test.scheduleID)
			}
			if got := states[0].Get("fleet_id"); got != test.fleetID {
				t.Errorf("fleet ID = %q, want %q", got, test.fleetID)
			}
		})
	}
}
