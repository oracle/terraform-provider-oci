// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package capacity_management

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_capacity_management "github.com/oracle/oci-go-sdk/v65/capacitymanagement"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func CapacityManagementOccmDemandSignalDeliveryFulfillmentsDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readCapacityManagementOccmDemandSignalDeliveryFulfillmentsWithContext,
		Schema: map[string]*schema.Schema{
			"filter": tfresource.DataSourceFiltersSchema(),
			"compartment_id": {
				Type:     schema.TypeString,
				Optional: true,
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
			"oci_committed_date_from": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"oci_committed_date_to": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"occm_demand_signal_delivery_fulfillment_collection": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"items": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"compartment_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"delayed_quantity": {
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
									"oci_committed_quantity": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"overdue_quantity": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"pending_supply_quantity": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"remaining_quantity": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"requestable_quantity": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"status": {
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
								},
							},
						},
					},
				},
			},
		},
	}
}

func readCapacityManagementOccmDemandSignalDeliveryFulfillmentsWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmDemandSignalDeliveryFulfillmentsDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type CapacityManagementOccmDemandSignalDeliveryFulfillmentsDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_capacity_management.DemandSignalClient
	Res    *oci_capacity_management.ListOccmDemandSignalDeliveryFulfillmentsResponse
}

func (s *CapacityManagementOccmDemandSignalDeliveryFulfillmentsDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *CapacityManagementOccmDemandSignalDeliveryFulfillmentsDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_capacity_management.ListOccmDemandSignalDeliveryFulfillmentsRequest{}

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

	if ociCommittedDateFrom, ok := s.D.GetOkExists("oci_committed_date_from"); ok {
		tmp := ociCommittedDateFrom.(string)
		request.OciCommittedDateFrom = &tmp
	}

	if ociCommittedDateTo, ok := s.D.GetOkExists("oci_committed_date_to"); ok {
		tmp := ociCommittedDateTo.(string)
		request.OciCommittedDateTo = &tmp
	}

	if status, ok := s.D.GetOkExists("status"); ok {
		request.Status = oci_capacity_management.ListOccmDemandSignalDeliveryFulfillmentsStatusEnum(status.(string))
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "capacity_management")

	response, err := s.Client.ListOccmDemandSignalDeliveryFulfillments(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	request.Page = s.Res.OpcNextPage

	for request.Page != nil {
		listResponse, err := s.Client.ListOccmDemandSignalDeliveryFulfillments(ctx, request)
		if err != nil {
			return err
		}

		s.Res.Items = append(s.Res.Items, listResponse.Items...)
		request.Page = listResponse.OpcNextPage
	}

	return nil
}

func (s *CapacityManagementOccmDemandSignalDeliveryFulfillmentsDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("CapacityManagementOccmDemandSignalDeliveryFulfillmentsDataSource-", CapacityManagementOccmDemandSignalDeliveryFulfillmentsDataSource(), s.D))
	resources := []map[string]interface{}{}
	occmDemandSignalDeliveryFulfillment := map[string]interface{}{}

	items := []interface{}{}
	for _, item := range s.Res.Items {
		items = append(items, OccmDemandSignalDeliveryFulfillmentSummaryToMap(item))
	}
	occmDemandSignalDeliveryFulfillment["items"] = items

	if f, fOk := s.D.GetOkExists("filter"); fOk {
		items = tfresource.ApplyFiltersInCollection(f.(*schema.Set), items, CapacityManagementOccmDemandSignalDeliveryFulfillmentsDataSource().Schema["occm_demand_signal_delivery_fulfillment_collection"].Elem.(*schema.Resource).Schema)
		occmDemandSignalDeliveryFulfillment["items"] = items
	}

	resources = append(resources, occmDemandSignalDeliveryFulfillment)
	if err := s.D.Set("occm_demand_signal_delivery_fulfillment_collection", resources); err != nil {
		return err
	}

	return nil
}

func OccmDemandSignalDeliveryFulfillmentSummaryToMap(obj oci_capacity_management.OccmDemandSignalDeliveryFulfillmentSummary) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	if obj.DelayedQuantity != nil {
		result["delayed_quantity"] = strconv.FormatInt(*obj.DelayedQuantity, 10)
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

	if obj.OciCommittedQuantity != nil {
		result["oci_committed_quantity"] = strconv.FormatInt(*obj.OciCommittedQuantity, 10)
	}

	if obj.OverdueQuantity != nil {
		result["overdue_quantity"] = strconv.FormatInt(*obj.OverdueQuantity, 10)
	}

	if obj.PendingSupplyQuantity != nil {
		result["pending_supply_quantity"] = strconv.FormatInt(*obj.PendingSupplyQuantity, 10)
	}

	if obj.RemainingQuantity != nil {
		result["remaining_quantity"] = strconv.FormatInt(*obj.RemainingQuantity, 10)
	}

	if obj.RequestableQuantity != nil {
		result["requestable_quantity"] = strconv.FormatInt(*obj.RequestableQuantity, 10)
	}

	result["status"] = string(obj.Status)

	if obj.SuppliedQuantity != nil {
		result["supplied_quantity"] = strconv.FormatInt(*obj.SuppliedQuantity, 10)
	}

	if obj.SystemTags != nil {
		result["system_tags"] = tfresource.SystemTagsToMap(obj.SystemTags)
	}

	return result
}
