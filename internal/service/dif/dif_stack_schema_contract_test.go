// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package dif

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_dif "github.com/oracle/oci-go-sdk/v65/dif"
)

// The public input names were introduced in the previous DIF integration.
// Raw generation uses namespace, but adopting that name would break existing HCL.
func TestDifNamespaceContract(t *testing.T) {
	for _, block := range []string{"oke", "omk"} {
		t.Run(block, func(t *testing.T) {
			resource := DifStackResource()
			fields := resource.Schema[block].Elem.(*schema.Resource).Schema
			if fields["namespace"] != nil || fields["namespace_name"] == nil {
				t.Fatal("existing namespace_name input contract changed")
			}
			if block == "oke" && !fields["namespace_name"].Required {
				t.Fatal("OKE namespace must remain required")
			}
			if block == "omk" && (!fields["namespace_name"].Optional || fields["namespace_name"].Required) {
				t.Fatal("new OMK creation must not require existing namespace selectors")
			}
			namespace := "tfns"
			data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
				block: []interface{}{map[string]interface{}{
					"instance_id": "tfns", "cluster_id": "cluster", "namespace_name": namespace,
				}},
			})
			crud := &DifStackResourceCrud{}
			crud.D = data
			var mapped map[string]interface{}
			if block == "oke" {
				request, err := crud.mapToOkeDetail("oke.0.%s")
				if err != nil || request.NamespaceName == nil || *request.NamespaceName != namespace {
					t.Fatalf("legacy OKE namespace request changed: %v", err)
				}
				mapped = OkeDetailToMap(oci_dif.OkeDetail{NamespaceName: &namespace})
			} else {
				request, err := crud.mapToOmkDetail("omk.0.%s")
				if err != nil || request.NamespaceName == nil || *request.NamespaceName != namespace {
					t.Fatalf("legacy OMK namespace request changed: %v", err)
				}
				mapped = OmkDetailToMap(oci_dif.OmkDetail{NamespaceName: &namespace})
			}
			if mapped["namespace_name"] != namespace || mapped["namespace"] != nil {
				t.Fatalf("legacy namespace response changed: %#v", mapped)
			}
		})
	}
	additional := DifStackResource().Schema["service_details"].Elem.(*schema.Resource).Schema["additional_details"].Elem.(*schema.Resource).Schema
	if additional["namespace"] == nil || !additional["namespace"].Computed {
		t.Fatal("existing computed additional_details.namespace output changed")
	}
}
