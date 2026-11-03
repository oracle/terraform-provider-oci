// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package queue

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func queueTestConfig(queueType string, fifo map[string]interface{}) map[string]interface{} {
	config := map[string]interface{}{
		"compartment_id": "test-compartment",
		"display_name":   "test-queue",
	}
	if queueType != "" {
		config["queue_type"] = queueType
	}
	if fifo != nil {
		config["fifo_config"] = []interface{}{fifo}
	}
	return config
}

func queueTestFIFOConfig() map[string]interface{} {
	return map[string]interface{}{
		"deduplication_window_seconds":   300,
		"is_content_based_dedup_enabled": "FALSE",
		"max_inflight_per_channel":       1,
	}
}

// Carry the protocol's raw configuration alongside state, including null and
// unknown values. Optional+Computed values in a plan can also contain old state.
func queueTestDiff(t *testing.T, prior, config map[string]interface{}, unknownType bool) (*terraform.InstanceDiff, error) {
	t.Helper()
	resource := QueueQueueResource()
	raw, err := schema.JSONMapToStateValue(config, resource.CoreConfigSchema())
	if err != nil {
		t.Fatal(err)
	}
	if unknownType {
		values := raw.AsValueMap()
		values["queue_type"] = cty.UnknownVal(cty.String)
		raw = cty.ObjectVal(values)
	}
	state := &terraform.InstanceState{Attributes: map[string]string{}}
	if prior != nil {
		data := schema.TestResourceDataRaw(t, resource.Schema, prior)
		data.SetId("test-queue-id")
		state = data.State()
		if _, exists := prior["queue_type"]; !exists {
			// Older provider state predates both FIFO fields entirely.
			delete(state.Attributes, "queue_type")
			for key := range state.Attributes {
				if strings.HasPrefix(key, "fifo_config.") {
					delete(state.Attributes, key)
				}
			}
		}
	}
	state.RawConfig = raw
	return resource.Diff(context.Background(), state, terraform.NewResourceConfigShimmed(raw, resource.CoreConfigSchema()), nil)
}

func TestQueueFIFOPlan(t *testing.T) {
	if err := QueueQueueResource().InternalValidate(nil, true); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name        string
		prior       string
		legacy      bool
		configure   func(map[string]interface{})
		wantReplace bool
		wantError   string
	}{
		{name: "standard to fifo", prior: "STANDARD", configure: func(c map[string]interface{}) {
			c["queue_type"] = "FIFO"
			c["fifo_config"] = []interface{}{queueTestFIFOConfig()}
		}, wantReplace: true},
		{name: "fifo to standard", prior: "FIFO", configure: func(c map[string]interface{}) {
			c["queue_type"] = "STANDARD"
			delete(c, "fifo_config")
		}, wantReplace: true},
		{name: "change window", prior: "FIFO", configure: func(c map[string]interface{}) {
			c["fifo_config"].([]interface{})[0].(map[string]interface{})["deduplication_window_seconds"] = 600
		}, wantReplace: true},
		{name: "change content deduplication", prior: "FIFO", configure: func(c map[string]interface{}) {
			c["fifo_config"].([]interface{})[0].(map[string]interface{})["is_content_based_dedup_enabled"] = "TRUE"
		}, wantReplace: true},
		{name: "mutable fifo update", prior: "FIFO", configure: func(c map[string]interface{}) {
			c["display_name"] = "renamed"
			c["visibility_in_seconds"] = 45
		}},
		{name: "omitted fifo settings preserve existing policy", prior: "FIFO", configure: func(c map[string]interface{}) {
			delete(c, "queue_type")
			delete(c, "fifo_config")
			c["display_name"] = "renamed"
		}},
		{name: "partial fifo settings preserve unspecified fields", prior: "FIFO", configure: func(c map[string]interface{}) {
			delete(c, "queue_type")
			c["fifo_config"] = []interface{}{map[string]interface{}{"deduplication_window_seconds": 300}}
		}},
		{name: "legacy standard state", legacy: true, configure: func(c map[string]interface{}) {
			c["display_name"] = "renamed"
		}},
		{name: "fifo defaults on create", configure: func(c map[string]interface{}) { c["queue_type"] = "FIFO" }},
		{name: "fifo settings with default standard type", configure: func(c map[string]interface{}) {
			c["fifo_config"] = []interface{}{queueTestFIFOConfig()}
		}, wantError: "fifo_config requires queue_type"},
		{name: "fifo settings with explicit standard type", prior: "STANDARD", configure: func(c map[string]interface{}) {
			c["fifo_config"] = []interface{}{queueTestFIFOConfig()}
		}, wantError: "fifo_config requires queue_type"},
		{name: "fifo cannot enable consumer groups", prior: "FIFO", configure: func(c map[string]interface{}) {
			c["capabilities"] = []interface{}{map[string]interface{}{"type": "CONSUMER_GROUPS"}}
		}, wantError: "CONSUMER_GROUPS"},
		{name: "fifo cannot enable consumer groups with mixed case", prior: "FIFO", configure: func(c map[string]interface{}) {
			c["capabilities"] = []interface{}{map[string]interface{}{"type": "consumer_groups"}}
		}, wantError: "CONSUMER_GROUPS"},
		{name: "fifo supports large messages", prior: "FIFO", configure: func(c map[string]interface{}) {
			c["capabilities"] = []interface{}{map[string]interface{}{"type": "LARGE_MESSAGES"}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var prior map[string]interface{}
			config := queueTestConfig(tc.prior, nil)
			if tc.prior != "" || tc.legacy {
				prior = queueTestConfig(tc.prior, nil)
			}
			if tc.prior == "FIFO" {
				prior = queueTestConfig("FIFO", queueTestFIFOConfig())
				config = queueTestConfig("FIFO", queueTestFIFOConfig())
			}
			tc.configure(config)
			diff, err := queueTestDiff(t, prior, config, false)
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("Diff() error = %v, want %q", err, tc.wantError)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if prior != nil && (diff != nil && diff.RequiresNew()) != tc.wantReplace {
				if diff != nil {
					for key, attribute := range diff.Attributes {
						if attribute.RequiresNew {
							t.Logf("replacement field %s: old=%q new=%q computed=%t", key, attribute.Old, attribute.New, attribute.NewComputed)
						}
					}
				}
				t.Fatalf("replacement = %t, want %t", diff != nil && diff.RequiresNew(), tc.wantReplace)
			}
		})
	}
}

func TestQueueFIFOReplacementDropsPriorConsumerGroups(t *testing.T) {
	prior := queueTestConfig("STANDARD", nil)
	prior["capabilities"] = []interface{}{map[string]interface{}{"type": "CONSUMER_GROUPS"}}
	config := queueTestConfig("FIFO", queueTestFIFOConfig())
	diff, err := queueTestDiff(t, prior, config, false)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Fatal("switching to FIFO must replace the queue when old consumer groups are omitted from configuration")
	}
}

func TestQueueFIFOReplacementRequiresExplicitType(t *testing.T) {
	prior := queueTestConfig("FIFO", queueTestFIFOConfig())
	prior["retention_in_seconds"] = 86400
	config := queueTestConfig("", queueTestFIFOConfig())
	config["retention_in_seconds"] = 120
	_, err := queueTestDiff(t, prior, config, false)
	if err == nil || !strings.Contains(err.Error(), "fifo_config requires queue_type") {
		t.Fatalf("replacement defaults to STANDARD unless FIFO is explicitly configured; got %v", err)
	}
}

func TestQueueFIFOUnknownTypePlan(t *testing.T) {
	for _, prior := range []map[string]interface{}{nil, queueTestConfig("FIFO", queueTestFIFOConfig())} {
		config := queueTestConfig("FIFO", queueTestFIFOConfig())
		if _, err := queueTestDiff(t, prior, config, true); err != nil {
			t.Fatalf("unknown queue type must defer cross-field checks: %v", err)
		}
	}
}

func TestQueueFIFOValueValidation(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		value       interface{}
		wantError   bool
	}{
		{name: "window lower boundary", field: "deduplication_window_seconds", value: 60},
		{name: "window upper boundary", field: "deduplication_window_seconds", value: 86400},
		{name: "window too small", field: "deduplication_window_seconds", value: 59, wantError: true},
		{name: "window too large", field: "deduplication_window_seconds", value: 86401, wantError: true},
		{name: "window zero", field: "deduplication_window_seconds", value: 0, wantError: true},
		{name: "one inflight message", field: "max_inflight_per_channel", value: 1},
		{name: "too many inflight messages", field: "max_inflight_per_channel", value: 2, wantError: true},
		{name: "zero inflight messages", field: "max_inflight_per_channel", value: 0, wantError: true},
		{name: "content deduplication enabled", field: "is_content_based_dedup_enabled", value: "TRUE"},
		{name: "content deduplication disabled", field: "is_content_based_dedup_enabled", value: "FALSE"},
		{name: "invalid content deduplication", field: "is_content_based_dedup_enabled", value: "yes", wantError: true},
		{name: "lowercase content deduplication", field: "is_content_based_dedup_enabled", value: "true", wantError: true},
		{name: "fifo type", field: "queue_type", value: "FIFO"},
		{name: "standard type", field: "queue_type", value: "STANDARD"},
		{name: "invalid type", field: "queue_type", value: "OTHER", wantError: true},
		{name: "lowercase type", field: "queue_type", value: "fifo", wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fifo := queueTestFIFOConfig()
			config := queueTestConfig("FIFO", fifo)
			if tc.field == "queue_type" {
				config[tc.field] = tc.value
				delete(config, "fifo_config")
			} else {
				fifo[tc.field] = tc.value
			}
			diagnostics := QueueQueueResource().Validate(terraform.NewResourceConfigRaw(config))
			if diagnostics.HasError() != tc.wantError {
				t.Fatalf("Validate() = %v, want error %t", diagnostics, tc.wantError)
			}
		})
	}
}
