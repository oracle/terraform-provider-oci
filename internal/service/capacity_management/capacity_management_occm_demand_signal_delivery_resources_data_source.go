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

func CapacityManagementOccmDemandSignalDeliveryResourcesDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readCapacityManagementOccmDemandSignalDeliveryResourcesWithContext,
		Schema: map[string]*schema.Schema{
			"filter": tfresource.DataSourceFiltersSchema(),
			"availability_domain": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
			},
			"capacity_move_request_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"compartment_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"occm_demand_signal_delivery_id": {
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
			"region": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"time_supplied_from": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"time_supplied_to": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"occm_demand_signal_delivery_resource_collection": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"items": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"availability_domain": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"capacity_move_request_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"compartment_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"demand_signal_delivery_id": {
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
									"region": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"resource_properties": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"capacity_allocation_id": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"quantity": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"system_tags": {
										Type:     schema.TypeMap,
										Computed: true,
										Elem:     schema.TypeString,
									},
									"time_supplied": {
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

func readCapacityManagementOccmDemandSignalDeliveryResourcesWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmDemandSignalDeliveryResourcesDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type CapacityManagementOccmDemandSignalDeliveryResourcesDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_capacity_management.DemandSignalClient
	Res    *oci_capacity_management.ListOccmDemandSignalDeliveryResourcesResponse
}

func (s *CapacityManagementOccmDemandSignalDeliveryResourcesDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *CapacityManagementOccmDemandSignalDeliveryResourcesDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_capacity_management.ListOccmDemandSignalDeliveryResourcesRequest{}

	if availabilityDomain, ok := s.D.GetOkExists("availability_domain"); ok {
		tmp := availabilityDomain.(string)
		request.AvailabilityDomain = &tmp
	}

	if capacityMoveRequestId, ok := s.D.GetOkExists("capacity_move_request_id"); ok {
		tmp := capacityMoveRequestId.(string)
		request.CapacityMoveRequestId = &tmp
	}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	if occmDemandSignalDeliveryId, ok := s.D.GetOkExists("occm_demand_signal_delivery_id"); ok {
		tmp := occmDemandSignalDeliveryId.(string)
		request.OccmDemandSignalDeliveryId = &tmp
	}

	if occmDemandSignalId, ok := s.D.GetOkExists("occm_demand_signal_id"); ok {
		tmp := occmDemandSignalId.(string)
		request.OccmDemandSignalId = &tmp
	}

	if occmDemandSignalItemId, ok := s.D.GetOkExists("occm_demand_signal_item_id"); ok {
		tmp := occmDemandSignalItemId.(string)
		request.OccmDemandSignalItemId = &tmp
	}

	if region, ok := s.D.GetOkExists("region"); ok {
		tmp := region.(string)
		request.Region = &tmp
	}

	if timeSuppliedFrom, ok := s.D.GetOkExists("time_supplied_from"); ok {
		tmp, err := time.Parse(time.RFC3339, timeSuppliedFrom.(string))
		if err != nil {
			return err
		}
		request.TimeSuppliedFrom = &oci_common.SDKTime{Time: tmp}
	}

	if timeSuppliedTo, ok := s.D.GetOkExists("time_supplied_to"); ok {
		tmp, err := time.Parse(time.RFC3339, timeSuppliedTo.(string))
		if err != nil {
			return err
		}
		request.TimeSuppliedTo = &oci_common.SDKTime{Time: tmp}
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "capacity_management")

	response, err := s.Client.ListOccmDemandSignalDeliveryResources(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	request.Page = s.Res.OpcNextPage

	for request.Page != nil {
		listResponse, err := s.Client.ListOccmDemandSignalDeliveryResources(ctx, request)
		if err != nil {
			return err
		}

		s.Res.Items = append(s.Res.Items, listResponse.Items...)
		request.Page = listResponse.OpcNextPage
	}

	return nil
}

func (s *CapacityManagementOccmDemandSignalDeliveryResourcesDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("CapacityManagementOccmDemandSignalDeliveryResourcesDataSource-", CapacityManagementOccmDemandSignalDeliveryResourcesDataSource(), s.D))
	resources := []map[string]interface{}{}
	occmDemandSignalDeliveryResource := map[string]interface{}{}

	items := []interface{}{}
	for _, item := range s.Res.Items {
		items = append(items, OccmDemandSignalDeliveryResourceSummaryToMap(item))
	}
	occmDemandSignalDeliveryResource["items"] = items

	if f, fOk := s.D.GetOkExists("filter"); fOk {
		items = tfresource.ApplyFiltersInCollection(f.(*schema.Set), items, CapacityManagementOccmDemandSignalDeliveryResourcesDataSource().Schema["occm_demand_signal_delivery_resource_collection"].Elem.(*schema.Resource).Schema)
		occmDemandSignalDeliveryResource["items"] = items
	}

	resources = append(resources, occmDemandSignalDeliveryResource)
	if err := s.D.Set("occm_demand_signal_delivery_resource_collection", resources); err != nil {
		return err
	}

	return nil
}

func OccmDemandSignalDeliveryResourcePropertiesToMap(obj *oci_capacity_management.OccmDemandSignalDeliveryResourceProperties) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.CapacityAllocationId != nil {
		result["capacity_allocation_id"] = string(*obj.CapacityAllocationId)
	}

	if obj.Quantity != nil {
		result["quantity"] = strconv.FormatInt(*obj.Quantity, 10)
	}

	return result
}

func OccmDemandSignalDeliveryResourceSummaryToMap(obj oci_capacity_management.OccmDemandSignalDeliveryResourceSummary) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AvailabilityDomain != nil {
		result["availability_domain"] = string(*obj.AvailabilityDomain)
	}

	if obj.CapacityMoveRequestId != nil {
		result["capacity_move_request_id"] = string(*obj.CapacityMoveRequestId)
	}

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	if obj.DemandSignalDeliveryId != nil {
		result["demand_signal_delivery_id"] = string(*obj.DemandSignalDeliveryId)
	}

	if obj.DemandSignalId != nil {
		result["demand_signal_id"] = string(*obj.DemandSignalId)
	}

	if obj.DemandSignalItemId != nil {
		result["demand_signal_item_id"] = string(*obj.DemandSignalItemId)
	}

	if obj.Region != nil {
		result["region"] = string(*obj.Region)
	}

	if obj.ResourceProperties != nil {
		result["resource_properties"] = []interface{}{OccmDemandSignalDeliveryResourcePropertiesToMap(obj.ResourceProperties)}
	}

	if obj.SystemTags != nil {
		result["system_tags"] = tfresource.SystemTagsToMap(obj.SystemTags)
	}

	if obj.TimeSupplied != nil {
		result["time_supplied"] = obj.TimeSupplied.String()
	}

	return result
}
