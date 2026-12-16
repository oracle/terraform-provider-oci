// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package capacity_management

import (
	"context"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_capacity_management "github.com/oracle/oci-go-sdk/v65/capacitymanagement"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func CapacityManagementOccmCapacityMoveRequestsDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readCapacityManagementOccmCapacityMoveRequestsWithContext,
		Schema: map[string]*schema.Schema{
			"filter": tfresource.DataSourceFiltersSchema(),
			"capacity_move_request_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"compartment_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"occm_demand_signal_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"occm_demand_signal_item_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"state": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"time_created_from": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"time_created_to": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"occm_capacity_move_request_collection": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"items": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"capacity_move_request_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"compartment_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"demand_signal_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"demand_signal_item_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"lifecycle_details": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"outstanding_quantity": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"request_reason": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"requested_quantity": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"state": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"supplied_quantity": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"system_tags": {
										Type:     schema.TypeMap,
										Computed: true,
										Elem:     schema.TypeString,
									},
									"time_completed": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"time_created": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"time_updated": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func readCapacityManagementOccmCapacityMoveRequestsWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmCapacityMoveRequestsDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type CapacityManagementOccmCapacityMoveRequestsDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_capacity_management.DemandSignalClient
	Res    *oci_capacity_management.ListOccmCapacityMoveRequestsResponse
}

func (s *CapacityManagementOccmCapacityMoveRequestsDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *CapacityManagementOccmCapacityMoveRequestsDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_capacity_management.ListOccmCapacityMoveRequestsRequest{}

	if capacityMoveRequestId, ok := s.D.GetOkExists("capacity_move_request_id"); ok {
		tmp := capacityMoveRequestId.(string)
		request.CapacityMoveRequestId = &tmp
	}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	if occmDemandSignalId, ok := s.D.GetOkExists("occm_demand_signal_id"); ok {
		tmp := occmDemandSignalId.(string)
		request.OccmDemandSignalId = &tmp
	}

	if occmDemandSignalItemId, ok := s.D.GetOkExists("occm_demand_signal_item_id"); ok {
		tmp := occmDemandSignalItemId.(string)
		request.OccmDemandSignalItemId = &tmp
	}

	if state, ok := s.D.GetOkExists("state"); ok {
		request.LifecycleState = oci_capacity_management.ListOccmCapacityMoveRequestsLifecycleStateEnum(state.(string))
	}

	if timeCreatedFrom, ok := s.D.GetOkExists("time_created_from"); ok {
		tmp, err := time.Parse(time.RFC3339, timeCreatedFrom.(string))
		if err != nil {
			return err
		}
		request.TimeCreatedFrom = &oci_common.SDKTime{Time: tmp}
	}

	if timeCreatedTo, ok := s.D.GetOkExists("time_created_to"); ok {
		tmp, err := time.Parse(time.RFC3339, timeCreatedTo.(string))
		if err != nil {
			return err
		}
		request.TimeCreatedTo = &oci_common.SDKTime{Time: tmp}
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "capacity_management")

	response, err := s.Client.ListOccmCapacityMoveRequests(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	request.Page = s.Res.OpcNextPage

	for request.Page != nil {
		listResponse, err := s.Client.ListOccmCapacityMoveRequests(ctx, request)
		if err != nil {
			return err
		}

		s.Res.Items = append(s.Res.Items, listResponse.Items...)
		request.Page = listResponse.OpcNextPage
	}

	return nil
}

func (s *CapacityManagementOccmCapacityMoveRequestsDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("CapacityManagementOccmCapacityMoveRequestsDataSource-", CapacityManagementOccmCapacityMoveRequestsDataSource(), s.D))
	resources := []map[string]interface{}{}
	occmCapacityMoveRequest := map[string]interface{}{}

	items := []interface{}{}
	for _, item := range s.Res.Items {
		items = append(items, OccmCapacityMoveRequestSummaryToMap(item))
	}
	occmCapacityMoveRequest["items"] = items

	if f, fOk := s.D.GetOkExists("filter"); fOk {
		items = tfresource.ApplyFiltersInCollection(f.(*schema.Set), items, CapacityManagementOccmCapacityMoveRequestsDataSource().Schema["occm_capacity_move_request_collection"].Elem.(*schema.Resource).Schema)
		occmCapacityMoveRequest["items"] = items
	}

	resources = append(resources, occmCapacityMoveRequest)
	if err := s.D.Set("occm_capacity_move_request_collection", resources); err != nil {
		return err
	}

	return nil
}

func OccmCapacityMoveRequestSummaryToMap(obj oci_capacity_management.OccmCapacityMoveRequestSummary) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.CapacityMoveRequestId != nil {
		result["capacity_move_request_id"] = string(*obj.CapacityMoveRequestId)
	}

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	if obj.DemandSignalId != nil {
		result["demand_signal_id"] = string(*obj.DemandSignalId)
	}

	if obj.DemandSignalItemId != nil {
		result["demand_signal_item_id"] = string(*obj.DemandSignalItemId)
	}

	if obj.LifecycleDetails != nil {
		result["lifecycle_details"] = string(*obj.LifecycleDetails)
	}

	if obj.OutstandingQuantity != nil {
		result["outstanding_quantity"] = strconv.FormatInt(*obj.OutstandingQuantity, 10)
	}

	result["request_reason"] = string(obj.RequestReason)

	if obj.RequestedQuantity != nil {
		result["requested_quantity"] = strconv.FormatInt(*obj.RequestedQuantity, 10)
	}

	result["state"] = string(obj.LifecycleState)

	if obj.SuppliedQuantity != nil {
		result["supplied_quantity"] = strconv.FormatInt(*obj.SuppliedQuantity, 10)
	}

	if obj.SystemTags != nil {
		result["system_tags"] = tfresource.SystemTagsToMap(obj.SystemTags)
	}

	if obj.TimeCompleted != nil {
		result["time_completed"] = obj.TimeCompleted.String()
	}

	if obj.TimeCreated != nil {
		result["time_created"] = obj.TimeCreated.String()
	}

	if obj.TimeUpdated != nil {
		result["time_updated"] = obj.TimeUpdated.String()
	}

	return result
}
