// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package dif

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tf_export "github.com/oracle/terraform-provider-oci/internal/commonexport"
	"github.com/oracle/terraform-provider-oci/internal/globalvar"
)

func TestFindDifStacks(t *testing.T) {
	for _, prefix := range []string{globalvar.TfEnvPrefix, globalvar.OciEnvPrefix, ""} {
		t.Setenv(prefix+globalvar.DiscoverAllStatesEnv, "")
	}
	const first = "ocid1.difstack.first"
	const second = "ocid1.difstack.second"
	const stale = "ocid1.difstack.stale"
	const deleted = "ocid1.difstack.deleted"
	const missing = "ocid1.difstack.missing"
	const listError = "ocid1.difstack.error"
	cases := []struct {
		name                                        string
		ids, calls, reads, resources                []string
		readErrors, callError, missing, parentFound bool
	}{
		{name: "all", calls: []string{""}, reads: []string{first, second, stale}, resources: []string{first, second}, readErrors: true},
		{name: "parent", ids: []string{"compartment"}, parentFound: true, calls: []string{""}, reads: []string{first, second, stale}, resources: []string{first, second}, readErrors: true},
		{name: "parent_and_stack", ids: []string{"compartment", first}, parentFound: true, calls: []string{""}, reads: []string{first, second, stale}, resources: []string{first, second}, readErrors: true},
		{name: "unfound_parent", ids: []string{"compartment"}, calls: []string{""}, reads: []string{first, second, stale}, resources: []string{first, second}, readErrors: true, missing: true},
		{name: "one", ids: []string{first}, calls: []string{first}, reads: []string{first}, resources: []string{first}},
		{name: "two", ids: []string{second, first}, calls: []string{first, second}, reads: []string{first, second}, resources: []string{first, second}},
		{name: "other", ids: []string{"ocid1.bucket.other"}, missing: true},
		{name: "list_error", ids: []string{listError}, calls: []string{listError}, callError: true, missing: true},
		{name: "missing", ids: []string{missing}, calls: []string{missing}, missing: true},
		{name: "stale", ids: []string{stale}, calls: []string{stale}, reads: []string{stale}, readErrors: true, missing: true},
		{name: "deleted", ids: []string{deleted}, calls: []string{deleted}, missing: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			originalResources, originalDatasources := tf_export.ResourcesMap, tf_export.DatasourcesMap
			originalNames := tf_export.ResourceNameCount
			tf_export.ResourceNameCount = map[string]int{}
			t.Cleanup(func() {
				tf_export.ResourcesMap = originalResources
				tf_export.DatasourcesMap = originalDatasources
				tf_export.ResourceNameCount = originalNames
			})
			calls, reads := []string{}, []string{}
			itemSchema := map[string]*schema.Schema{
				"id":           {Type: schema.TypeString, Computed: true},
				"display_name": {Type: schema.TypeString, Computed: true},
				"state":        {Type: schema.TypeString, Computed: true},
			}
			tf_export.ResourcesMap = map[string]*schema.Resource{"oci_dif_stack": {
				Schema: itemSchema,
				ReadContext: func(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
					id := d.Id()
					reads = append(reads, id)
					if id == stale {
						d.SetId("")
						return nil
					}
					if err := d.Set("display_name", id); err != nil {
						return diag.FromErr(err)
					}
					return diag.FromErr(d.Set("state", "ACTIVE"))
				},
			}}
			tf_export.DatasourcesMap = map[string]*schema.Resource{"oci_dif_stacks": {
				Schema: map[string]*schema.Schema{
					"compartment_id": {Type: schema.TypeString, Required: true},
					"display_name":   {Type: schema.TypeString, Optional: true},
					"id":             {Type: schema.TypeString, Optional: true},
					"stack_collection": {Type: schema.TypeList, Computed: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
						"items": {Type: schema.TypeList, Computed: true, Elem: &schema.Resource{Schema: itemSchema}},
					}}},
				},
				ReadContext: func(_ context.Context, d *schema.ResourceData, _ interface{}) diag.Diagnostics {
					id := d.Get("id").(string)
					calls = append(calls, id)
					if d.Get("compartment_id") != "compartment" || d.Get("display_name") != "fixture" {
						return diag.Errorf("discovery query changed")
					}
					if id == listError {
						return diag.FromErr(fmt.Errorf("target list failed"))
					}
					items := []interface{}{}
					for _, candidate := range []string{first, second, stale, deleted} {
						if id != "" && candidate != id {
							continue
						}
						state := "ACTIVE"
						if candidate == deleted {
							state = "DELETED"
						}
						items = append(items, map[string]interface{}{"id": candidate, "display_name": candidate, "state": state})
					}
					d.SetId("stacks")
					return diag.FromErr(d.Set("stack_collection", []interface{}{map[string]interface{}{"items": items}}))
				},
			}}
			ctx := &tf_export.ResourceDiscoveryContext{ExpectedResourceIds: tf_export.ConvertStringSliceToSet(tc.ids, true)}
			if tc.parentFound {
				ctx.ExpectedResourceIds["compartment"] = true
			}
			parent := &tf_export.OCIResource{CompartmentId: "compartment", TerraformResource: tf_export.TerraformResource{Id: "compartment", TerraformName: "compartment"}}
			query := map[string]string{"display_name": "'fixture'"}
			association := &tf_export.TerraformResourceAssociation{TerraformResourceHints: exportDifStackHints, DatasourceQueryParams: query}
			finder := association.FindResourcesOverrideFn
			if finder == nil {
				finder = tf_export.FindResourcesGeneric
			}
			graph := tf_export.TerraformResourceGraph{}
			resources, err := finder(ctx, association, parent, &graph)
			if (err != nil) != tc.callError {
				t.Fatalf("call error=%v", err)
			}
			ids := []string{}
			for _, resource := range resources {
				ids = append(ids, resource.Id)
				ctx.ExpectedResourceIds[resource.Id] = true
			}
			if !slices.Equal(calls, tc.calls) || !slices.Equal(reads, tc.reads) || !slices.Equal(ids, tc.resources) {
				t.Fatalf("calls=%v reads=%v resources=%v", calls, reads, ids)
			}
			if len(query) != 1 || query["display_name"] != "'fixture'" {
				t.Fatalf("shared query mutated: %v", query)
			}
			if (len(ctx.ErrorList.Errors) > 0) != tc.readErrors {
				t.Fatalf("discovery errors=%v", ctx.ErrorList.Errors)
			}
			before := len(ctx.ErrorList.Errors)
			ctx.PostValidate()
			if (len(ctx.ErrorList.Errors) > before) != tc.missing {
				t.Fatalf("missing ID check changed: %v", ctx.ErrorList.Errors)
			}
		})
	}
}
