// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package core

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_core "github.com/oracle/oci-go-sdk/v65/core"

	"github.com/oracle/terraform-provider-oci/internal/client"
)

func TestComputeHpcIslandsSDKv2ProtocolState(t *testing.T) {
	const name = "oci_core_compute_capacity_topology_compute_hpc_islands"
	var pages []string
	base := newCoreWorkRequestTestBaseClient(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet || request.URL.Path != "/20160918/computeCapacityTopologies/topology-id/computeHpcIslands" {
			return nil, fmt.Errorf("unexpected request: %s %s", request.Method, request.URL.Path)
		}
		page := request.URL.Query().Get("page")
		pages = append(pages, page)
		switch page {
		case "":
			response := coreWorkRequestTestResponse(request, http.StatusOK, `{"items":[{"id":"legacy"},{"id":"populated","fabricDetails":{"fabricType":"XGMI","isIpv6Enabled":true,"planes":4}}]}`)
			response.Header.Set("opc-next-page", "second")
			return response, nil
		case "second":
			return coreWorkRequestTestResponse(request, http.StatusOK, `{"items":[{"id":"partial","fabricDetails":{"fabricType":"GFAB","isIpv6Enabled":null}},{"id":"unknown","fabricDetails":{"fabricType":null,"isIpv6Enabled":null,"planes":null}},{"id":"explicit","fabricDetails":{"fabricType":"XGMI","isIpv6Enabled":false,"planes":0}},{"id":"unknown-type","fabricDetails":{"isIpv6Enabled":true}}]}`), nil
		}
		return nil, fmt.Errorf("unexpected page %q", page)
	})
	dataSource := CoreComputeCapacityTopologyComputeHpcIslandsDataSource()
	sdk := &schema.Provider{DataSourcesMap: map[string]*schema.Resource{name: dataSource}}
	sdk.SetMeta(&client.OracleClients{SdkClientMap: map[string]interface{}{
		"oci_core.ComputeClient": &oci_core.ComputeClient{BaseClient: base},
	}})
	server := sdk.GRPCProvider()
	stateType := dataSource.CoreConfigSchema().ImpliedType()

	read := func(t *testing.T, filter cty.Value) cty.Value {
		t.Helper()
		pages = nil
		args := make(map[string]cty.Value)
		for name, typ := range stateType.AttributeTypes() {
			args[name] = cty.NullVal(typ)
		}
		args["compute_capacity_topology_id"] = cty.StringVal("topology-id")
		args["filter"] = filter
		config, err := msgpack.Marshal(cty.ObjectVal(args), stateType)
		if err != nil {
			t.Fatal(err)
		}
		response, err := server.ReadDataSource(context.Background(), &tfprotov5.ReadDataSourceRequest{
			TypeName: name,
			Config:   &tfprotov5.DynamicValue{MsgPack: config},
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, diagnostic := range response.Diagnostics {
			if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
				t.Fatalf("%s: %s", diagnostic.Summary, diagnostic.Detail)
			}
		}
		if response.State == nil {
			t.Fatal("provider returned no state")
		}
		if !slices.Equal(pages, []string{"", "second"}) {
			t.Fatalf("fetched pages %v, want first and second pages", pages)
		}
		state, err := msgpack.Unmarshal(response.State.MsgPack, stateType)
		if err != nil {
			t.Fatal(err)
		}
		return state.GetAttr("compute_hpc_island_collection").Index(cty.NumberIntVal(0)).GetAttr("items")
	}

	t.Run("fabric defaults and populated values", func(t *testing.T) {
		items := read(t, cty.SetValEmpty(stateType.AttributeType("filter").ElementType()))
		if items.LengthInt() != 6 {
			t.Fatalf("got %d islands, want 6", items.LengthInt())
		}
		if details := items.Index(cty.NumberIntVal(0)).GetAttr("fabric_details"); details.LengthInt() != 0 {
			t.Fatalf("omitted fabric details returned %s", details.GoString())
		}
		unknown := items.Index(cty.NumberIntVal(3)).GetAttr("fabric_details")
		nullFabric := cty.ObjectVal(map[string]cty.Value{
			"fabric_type":    cty.NullVal(cty.String),
			"is_ipv6enabled": cty.NullVal(cty.Bool),
			"planes":         cty.NullVal(cty.Number),
		})
		if unknown.LengthInt() != 1 || !unknown.Index(cty.NumberIntVal(0)).RawEquals(nullFabric) {
			t.Fatalf("all-unknown fabric details returned %s", unknown.GoString())
		}
		for _, want := range []struct {
			index      int64
			fabricType string
			ipv6       bool
			planes     int64
		}{
			{1, "XGMI", true, 4},
			{2, "GFAB", false, 0},
			{4, "XGMI", false, 0},
			{5, "", true, 0},
		} {
			details := items.Index(cty.NumberIntVal(want.index)).GetAttr("fabric_details")
			expected := cty.ObjectVal(map[string]cty.Value{
				"fabric_type":    cty.StringVal(want.fabricType),
				"is_ipv6enabled": cty.BoolVal(want.ipv6),
				"planes":         cty.NumberIntVal(want.planes),
			})
			if details.LengthInt() != 1 || !details.Index(cty.NumberIntVal(0)).RawEquals(expected) {
				t.Errorf("island %d fabric details = %s, want [%s]", want.index, details.GoString(), expected.GoString())
			}
		}
	})

	t.Run("GFAB filter finds the island on the second page", func(t *testing.T) {
		filter := cty.SetVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
			"name":   cty.StringVal("fabric_details.fabric_type"),
			"values": cty.ListVal([]cty.Value{cty.StringVal("GFAB")}),
			"regex":  cty.False,
		})})
		items := read(t, filter)
		if items.LengthInt() != 1 || !items.Index(cty.NumberIntVal(0)).GetAttr("id").RawEquals(cty.StringVal("partial")) {
			t.Fatalf("filter returned %s, want only the GFAB island", items.GoString())
		}
	})
}
