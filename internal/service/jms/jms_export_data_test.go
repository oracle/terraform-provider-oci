// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package jms

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_jms "github.com/oracle/oci-go-sdk/v65/jms"
)

func TestExportDataTaskDetailsMapping(t *testing.T) {
	filters := map[string]interface{}{
		"application_labels":         []interface{}{"production"},
		"cvss_score_greater_than":    7.5,
		"cvss_score_less_than":       9.5,
		"library_name_contains":      []interface{}{"logging"},
		"library_name_equal_to":      []interface{}{"log4j"},
		"security_statuses":          []interface{}{"UP_TO_DATE"},
		"vulnerability_key_contains": []interface{}{"CVE-2026"},
		"vulnerability_key_equal_to": []interface{}{"CVE-2026-1234"},
	}
	d := schema.TestResourceDataRaw(t, JmsTaskScheduleResource().Schema, map[string]interface{}{
		"task_details": []interface{}{map[string]interface{}{
			"task_type": "EXPORT_DATA",
			"export_data_task_request": []interface{}{map[string]interface{}{
				"display_name":                 "weekly export",
				"export_duration":              "LAST_30_DAYS",
				"export_resources":             "MANAGED_INSTANCE_JAVA_RUNTIME_APPLICATION_LIBRARY",
				"is_cross_region_acknowledged": true,
				"target_bucket_name":           "reports",
				"target_bucket_namespace":      "namespace",
				"target_bucket_region":         "us-ashburn-1",
				"export_data_filters":          []interface{}{filters},
			}},
		}},
	})
	crud := &JmsTaskScheduleResourceCrud{}
	crud.D = d

	details, err := crud.mapToTaskDetails("task_details.0.%s")
	if err != nil {
		t.Fatal(err)
	}
	exportTask, ok := details.(oci_jms.ExportDataTaskDetails)
	if !ok || exportTask.ExportDataTaskRequest == nil {
		t.Fatalf("task details = %#v, want EXPORT_DATA request", details)
	}
	request := exportTask.ExportDataTaskRequest
	if request.DisplayName == nil || *request.DisplayName != "weekly export" || request.ExportDuration != oci_jms.ExportDurationLast30Days || request.ExportResources != oci_jms.ExportResourcesManagedInstanceJavaRuntimeApplicationLibrary {
		t.Fatalf("export request fields were lost: %#v", request)
	}
	if request.ExportDataFilters == nil {
		t.Fatal("export filters were lost")
	}
	got := ExportDataFiltersToMap(request.ExportDataFilters)
	for field, want := range map[string]interface{}{
		"application_labels":         []string{"production"},
		"cvss_score_greater_than":    float32(7.5),
		"cvss_score_less_than":       float32(9.5),
		"library_name_contains":      []string{"logging"},
		"library_name_equal_to":      []string{"log4j"},
		"vulnerability_key_contains": []string{"CVE-2026"},
		"vulnerability_key_equal_to": []string{"CVE-2026-1234"},
	} {
		if !reflect.DeepEqual(got[field], want) {
			t.Errorf("%s = %#v, want %#v", field, got[field], want)
		}
	}
	if want := []oci_jms.JreSecurityStatusEnum{oci_jms.JreSecurityStatusUpToDate}; !reflect.DeepEqual(got["security_statuses"], want) {
		t.Errorf("security statuses = %#v, want %#v", got["security_statuses"], want)
	}
	mapped := TaskDetailsToMap(&details)
	if mapped["task_type"] != "EXPORT_DATA" {
		t.Fatalf("mapped task type = %#v", mapped["task_type"])
	}
}

func TestFleetExportSettingIncludesNewFilters(t *testing.T) {
	d := schema.TestResourceDataRaw(t, JmsFleetExportSettingDataSource().Schema, map[string]interface{}{
		"fleet_id": "fleet-id",
	})
	greaterThan, lessThan := float32(7.5), float32(9.5)
	crud := &JmsFleetExportSettingDataSourceCrud{
		D: d,
		Res: &oci_jms.GetExportSettingResponse{ExportSetting: oci_jms.ExportSetting{
			ExportDataFilters: &oci_jms.ExportDataFilters{
				ApplicationLabels:        []string{"production"},
				CvssScoreGreaterThan:     &greaterThan,
				CvssScoreLessThan:        &lessThan,
				LibraryNameContains:      []string{"logging"},
				LibraryNameEqualTo:       []string{"log4j"},
				VulnerabilityKeyContains: []string{"CVE-2026"},
				VulnerabilityKeyEqualTo:  []string{"CVE-2026-1234"},
			},
		}},
	}
	if err := crud.SetData(); err != nil {
		t.Fatal(err)
	}
	for field, want := range map[string]interface{}{
		"application_labels.0":         "production",
		"cvss_score_greater_than":      float64(7.5),
		"cvss_score_less_than":         float64(9.5),
		"library_name_contains.0":      "logging",
		"library_name_equal_to.0":      "log4j",
		"vulnerability_key_contains.0": "CVE-2026",
		"vulnerability_key_equal_to.0": "CVE-2026-1234",
	} {
		if got := d.Get("export_data_filters.0." + field); got != want {
			t.Errorf("%s = %#v, want %#v", field, got, want)
		}
	}
}
