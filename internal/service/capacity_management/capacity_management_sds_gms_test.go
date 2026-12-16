// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package capacity_management

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/oracle/terraform-provider-oci/internal/tfresource"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci "github.com/oracle/oci-go-sdk/v65/capacitymanagement"
	"github.com/oracle/oci-go-sdk/v65/common"
)

// Only signing is omitted: the real SDK encodes requests and decodes HTTP responses.
// These tests run without OCI credentials or changes to a tenancy.
type sdsNoopSigner struct{}

func (sdsNoopSigner) Sign(*http.Request) error { return nil }

type sdsReader interface {
	GetWithContext(context.Context) error
	SetData() error
}

func TestUnitSdsGmsReadOperations(t *testing.T) {
	type testCase struct {
		name, path, body, attribute, want string
		resource                          func() *schema.Resource
		input                             map[string]interface{}
		reader                            func(*schema.ResourceData, *oci.DemandSignalClient) sdsReader
	}
	cases := []testCase{
		{"customer_group_config", "/occmCustomerGroupConfig", `{"items":[{"item":"settings","itemProperties":{"nested":"{\"enabled\":true}"}}]}`, "items.0.item_properties.nested", `{"enabled":true}`, CapacityManagementOccmCustomerGroupConfigDataSource, map[string]interface{}{"compartment_id": "compartment"}, func(d *schema.ResourceData, c *oci.DemandSignalClient) sdsReader {
			return &CapacityManagementOccmCustomerGroupConfigDataSourceCrud{D: d, Client: c}
		}},
		{"notification_get", "/occmDemandSignalNotificationConfs/notification", `{"id":"notification","compartmentId":"compartment","notificationType":"DEMAND_SIGNAL_UPDATES","region":"us-ashburn-1","topicCompartmentId":"compartment","topicId":"topic","lifecycleState":"ACTIVE","validationStatus":"SUCCEEDED"}`, "topic_id", "topic", CapacityManagementOccmDemandSignalNotificationConfDataSource, map[string]interface{}{"occm_demand_signal_notification_conf_id": "notification"}, func(d *schema.ResourceData, c *oci.DemandSignalClient) sdsReader {
			return &CapacityManagementOccmDemandSignalNotificationConfDataSourceCrud{D: d, Client: c}
		}},
		{"notification_list", "/occmDemandSignalNotificationConfs", `{"items":[{"id":"notification","compartmentId":"compartment","notificationType":"DEMAND_SIGNAL_UPDATES","region":"us-ashburn-1","topicCompartmentId":"compartment","topicId":"topic","lifecycleState":"ACTIVE","validationStatus":"SUCCEEDED"}]}`, "occm_demand_signal_notification_conf_collection.0.items.0.id", "notification", CapacityManagementOccmDemandSignalNotificationConfsDataSource, map[string]interface{}{"compartment_id": "compartment"}, func(d *schema.ResourceData, c *oci.DemandSignalClient) sdsReader {
			return &CapacityManagementOccmDemandSignalNotificationConfsDataSourceCrud{D: d, Client: c}
		}},
		{"item_fulfillment_get", "/occmDemandSignalItemFulfillments/item", `{"demandSignalItemId":"item","compartmentId":"compartment","suppliedQuantity":9007199254740993}`, "supplied_quantity", "9007199254740993", CapacityManagementOccmDemandSignalItemFulfillmentDataSource, map[string]interface{}{"occm_demand_signal_item_id": "item"}, func(d *schema.ResourceData, c *oci.DemandSignalClient) sdsReader {
			return &CapacityManagementOccmDemandSignalItemFulfillmentDataSourceCrud{D: d, Client: c}
		}},
		{"item_fulfillment_list", "/occmDemandSignalItemFulfillments", `{"items":[{"demandSignalItemId":"item","compartmentId":"compartment"}]}`, "occm_demand_signal_item_fulfillment_collection.0.items.0.demand_signal_item_id", "item", CapacityManagementOccmDemandSignalItemFulfillmentsDataSource, map[string]interface{}{"compartment_id": "compartment"}, func(d *schema.ResourceData, c *oci.DemandSignalClient) sdsReader {
			return &CapacityManagementOccmDemandSignalItemFulfillmentsDataSourceCrud{D: d, Client: c}
		}},
		{"delivery_fulfillment_get", "/occmDemandSignalDeliveryFulfillments/delivery", `{"demandSignalDeliveryId":"delivery","compartmentId":"compartment"}`, "demand_signal_delivery_id", "delivery", CapacityManagementOccmDemandSignalDeliveryFulfillmentDataSource, map[string]interface{}{"occm_demand_signal_delivery_id": "delivery"}, func(d *schema.ResourceData, c *oci.DemandSignalClient) sdsReader {
			return &CapacityManagementOccmDemandSignalDeliveryFulfillmentDataSourceCrud{D: d, Client: c}
		}},
		{"delivery_fulfillment_list", "/occmDemandSignalDeliveryFulfillments", `{"items":[{"demandSignalDeliveryId":"delivery","compartmentId":"compartment"}]}`, "occm_demand_signal_delivery_fulfillment_collection.0.items.0.demand_signal_delivery_id", "delivery", CapacityManagementOccmDemandSignalDeliveryFulfillmentsDataSource, map[string]interface{}{"compartment_id": "compartment"}, func(d *schema.ResourceData, c *oci.DemandSignalClient) sdsReader {
			return &CapacityManagementOccmDemandSignalDeliveryFulfillmentsDataSourceCrud{D: d, Client: c}
		}},
		{"delivery_resources", "/occmDemandSignalDeliveryResources", `{"items":[]}`, "occm_demand_signal_delivery_resource_collection.0.items.#", "0", CapacityManagementOccmDemandSignalDeliveryResourcesDataSource, map[string]interface{}{"compartment_id": "compartment", "occm_demand_signal_delivery_id": "delivery"}, func(d *schema.ResourceData, c *oci.DemandSignalClient) sdsReader {
			return &CapacityManagementOccmDemandSignalDeliveryResourcesDataSourceCrud{D: d, Client: c}
		}},
		{"holding_availabilities", "/occmDemandSignalDeliveryHoldingAvailabilities", `{"items":[]}`, "occm_demand_signal_delivery_holding_availability_collection.0.items.#", "0", CapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesDataSource, map[string]interface{}{"compartment_id": "compartment", "occm_demand_signal_delivery_id": "delivery"}, func(d *schema.ResourceData, c *oci.DemandSignalClient) sdsReader {
			return &CapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesDataSourceCrud{D: d, Client: c}
		}},
		{"capacity_move_get", "/occmCapacityMoveRequests/move", `{"capacityMoveRequestId":"move","compartmentId":"compartment","timeCompleted":null}`, "capacity_move_request_id", "move", CapacityManagementOccmCapacityMoveRequestDataSource, map[string]interface{}{"occm_capacity_move_request_id": "move"}, func(d *schema.ResourceData, c *oci.DemandSignalClient) sdsReader {
			return &CapacityManagementOccmCapacityMoveRequestDataSourceCrud{D: d, Client: c}
		}},
		{"capacity_move_list", "/occmCapacityMoveRequests", `{"items":[{"capacityMoveRequestId":"move","compartmentId":"compartment","timeCompleted":null}]}`, "occm_capacity_move_request_collection.0.items.0.capacity_move_request_id", "move", CapacityManagementOccmCapacityMoveRequestsDataSource, map[string]interface{}{"compartment_id": "compartment"}, func(d *schema.ResourceData, c *oci.DemandSignalClient) sdsReader {
			return &CapacityManagementOccmCapacityMoveRequestsDataSourceCrud{D: d, Client: c}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.resource()
			if err := schema.InternalMap(r.Schema).InternalValidate(nil); err != nil {
				t.Fatal(err)
			}
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				calls++
				if req.Method != "GET" || req.URL.Path != "/20231107"+tc.path {
					t.Errorf("unexpected request: %s %s", req.Method, req.URL.String())
				}
				if _, ok := tc.input["compartment_id"]; ok && req.URL.Query().Get("compartmentId") != "compartment" {
					t.Errorf("missing compartment filter: %s", req.URL)
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			c := &oci.DemandSignalClient{BaseClient: common.BaseClient{HTTPClient: server.Client(), Signer: sdsNoopSigner{}, Host: server.URL, BasePath: "20231107", UserAgent: "tersi-unit"}}
			d := schema.TestResourceDataRaw(t, r.Schema, tc.input)
			reader := tc.reader(d, c)
			if err := reader.GetWithContext(context.Background()); err != nil {
				t.Fatal(err)
			}
			if err := reader.SetData(); err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprint(d.Get(tc.attribute)); got != tc.want {
				t.Errorf("%s = %q, want %q", tc.attribute, got, tc.want)
			}
			if calls != 1 {
				t.Errorf("GET requests = %d, want 1", calls)
			}
			if d.Id() == "" {
				t.Error("data source ID is empty")
			}
		})
	}
}

func TestUnitNotificationPagination(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		q := r.URL.Query()
		if q.Get("compartmentId") != "compartment" || q.Get("topicId") != "topic" || q.Get("lifecycleState") != "ACTIVE" || q.Get("notificationType") != "DEMAND_SIGNAL_UPDATES" {
			t.Errorf("lost query filters: %s", r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			w.Header().Set("opc-next-page", "next")
		} else if calls != 2 || q.Get("page") != "next" {
			t.Errorf("unexpected pagination request: %s", r.URL)
		}
		fmt.Fprintf(w, `{"items":[{"id":"notification-%d","notificationType":"DEMAND_SIGNAL_UPDATES","lifecycleState":"ACTIVE"}]}`, calls)
	}))
	defer server.Close()
	c := &oci.DemandSignalClient{BaseClient: common.BaseClient{HTTPClient: server.Client(), Signer: sdsNoopSigner{}, Host: server.URL, BasePath: "20231107", UserAgent: "tersi-unit"}}
	d := schema.TestResourceDataRaw(t, CapacityManagementOccmDemandSignalNotificationConfsDataSource().Schema, map[string]interface{}{"compartment_id": "compartment", "topic_id": "topic", "state": "ACTIVE", "notification_type": "DEMAND_SIGNAL_UPDATES"})
	crud := &CapacityManagementOccmDemandSignalNotificationConfsDataSourceCrud{D: d, Client: c}
	if err := crud.GetWithContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := crud.SetData(); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || d.Get("occm_demand_signal_notification_conf_collection.0.items.#") != 2 {
		t.Fatalf("pagination lost records: calls=%d state=%#v", calls, d.Get("occm_demand_signal_notification_conf_collection"))
	}
}

func TestUnitNotificationCrudRequests(t *testing.T) {
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		wantPath := "/20231107/occmDemandSignalNotificationConfs"
		if r.Method != "POST" {
			wantPath += "/notification"
		}
		if r.URL.Path != wantPath {
			t.Errorf("request path = %s, want %s", r.URL.Path, wantPath)
		}
		if r.Method == "POST" && r.Header.Get("opc-retry-token") == "" {
			t.Error("Create request has no idempotency token")
		}

		w.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" || r.Method == "PUT" {
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body["topicId"] != "topic" || body["notificationType"] != "DEMAND_SIGNAL_UPDATES" {
				t.Errorf("incorrect body: %#v", body)
			}
			if r.Method == "POST" && body["compartmentId"] != "compartment" {
				t.Errorf("missing ownership: %#v", body)
			}
		}
		if r.Method == "DELETE" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method == "POST" {
			w.WriteHeader(http.StatusCreated)
		}
		fmt.Fprint(w, `{"id":"notification","compartmentId":"compartment","notificationType":"DEMAND_SIGNAL_UPDATES","region":"us-ashburn-1","topicCompartmentId":"compartment","topicId":"topic","lifecycleState":"ACTIVE"}`)
	}))
	defer server.Close()
	c := &oci.DemandSignalClient{BaseClient: common.BaseClient{HTTPClient: server.Client(), Signer: sdsNoopSigner{}, Host: server.URL, BasePath: "20231107", UserAgent: "tersi-unit"}}
	r := CapacityManagementOccmDemandSignalNotificationConfResource()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"compartment_id": "compartment", "notification_type": "DEMAND_SIGNAL_UPDATES", "region": "us-ashburn-1", "topic_compartment_id": "compartment", "topic_id": "topic"})
	if !r.Schema["compartment_id"].ForceNew {
		t.Fatal("owning compartment changes must require replacement")
	}
	crud := &CapacityManagementOccmDemandSignalNotificationConfResourceCrud{Client: c}
	crud.D = d
	if err := crud.CreateWithContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	d.SetId(crud.ID())
	if err := crud.GetWithContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := crud.SetData(); err != nil {
		t.Fatal(err)
	}
	if err := crud.UpdateWithContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	// A successful synchronous DELETE must not trigger another GET.
	if err := tfresource.DeleteResourceWithContext(context.Background(), d, crud); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(methods) != "[POST GET PUT DELETE]" {
		t.Fatalf("unexpected CRUD sequence: %v", methods)
	}
}
