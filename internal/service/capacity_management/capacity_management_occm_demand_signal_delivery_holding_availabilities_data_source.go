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

func CapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readCapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesWithContext,
		Schema: map[string]*schema.Schema{
			"filter": tfresource.DataSourceFiltersSchema(),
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
			"time_available_from": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"time_available_to": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"time_expires_from": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"time_expires_to": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"occm_demand_signal_delivery_holding_availability_collection": {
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
									"context": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"demand_display_name": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"demand_signal_namespace": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"resource_name": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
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
									"expiry_interval_in_days": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"holding_quantity": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"source_location": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"availability_domain": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"region": {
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
									"time_available": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"time_expires": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"time_oci_committed": {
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

func readCapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &CapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DemandSignalClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type CapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_capacity_management.DemandSignalClient
	Res    *oci_capacity_management.ListOccmDemandSignalDeliveryHoldingAvailabilitiesResponse
}

func (s *CapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *CapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_capacity_management.ListOccmDemandSignalDeliveryHoldingAvailabilitiesRequest{}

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

	if timeAvailableFrom, ok := s.D.GetOkExists("time_available_from"); ok {
		tmp, err := time.Parse(time.RFC3339, timeAvailableFrom.(string))
		if err != nil {
			return err
		}
		request.TimeAvailableFrom = &oci_common.SDKTime{Time: tmp}
	}

	if timeAvailableTo, ok := s.D.GetOkExists("time_available_to"); ok {
		tmp, err := time.Parse(time.RFC3339, timeAvailableTo.(string))
		if err != nil {
			return err
		}
		request.TimeAvailableTo = &oci_common.SDKTime{Time: tmp}
	}

	if timeExpiresFrom, ok := s.D.GetOkExists("time_expires_from"); ok {
		tmp, err := time.Parse(time.RFC3339, timeExpiresFrom.(string))
		if err != nil {
			return err
		}
		request.TimeExpiresFrom = &oci_common.SDKTime{Time: tmp}
	}

	if timeExpiresTo, ok := s.D.GetOkExists("time_expires_to"); ok {
		tmp, err := time.Parse(time.RFC3339, timeExpiresTo.(string))
		if err != nil {
			return err
		}
		request.TimeExpiresTo = &oci_common.SDKTime{Time: tmp}
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "capacity_management")

	response, err := s.Client.ListOccmDemandSignalDeliveryHoldingAvailabilities(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	request.Page = s.Res.OpcNextPage

	for request.Page != nil {
		listResponse, err := s.Client.ListOccmDemandSignalDeliveryHoldingAvailabilities(ctx, request)
		if err != nil {
			return err
		}

		s.Res.Items = append(s.Res.Items, listResponse.Items...)
		request.Page = listResponse.OpcNextPage
	}

	return nil
}

func (s *CapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("CapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesDataSource-", CapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesDataSource(), s.D))
	resources := []map[string]interface{}{}
	occmDemandSignalDeliveryHoldingAvailability := map[string]interface{}{}

	items := []interface{}{}
	for _, item := range s.Res.Items {
		items = append(items, OccmDemandSignalDeliveryHoldingAvailabilitySummaryToMap(item))
	}
	occmDemandSignalDeliveryHoldingAvailability["items"] = items

	if f, fOk := s.D.GetOkExists("filter"); fOk {
		items = tfresource.ApplyFiltersInCollection(f.(*schema.Set), items, CapacityManagementOccmDemandSignalDeliveryHoldingAvailabilitiesDataSource().Schema["occm_demand_signal_delivery_holding_availability_collection"].Elem.(*schema.Resource).Schema)
		occmDemandSignalDeliveryHoldingAvailability["items"] = items
	}

	resources = append(resources, occmDemandSignalDeliveryHoldingAvailability)
	if err := s.D.Set("occm_demand_signal_delivery_holding_availability_collection", resources); err != nil {
		return err
	}

	return nil
}

func OccmCommittedCapacityContextToMap(obj *oci_capacity_management.OccmCommittedCapacityContext) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.DemandDisplayName != nil {
		result["demand_display_name"] = string(*obj.DemandDisplayName)
	}

	if obj.DemandSignalNamespace != nil {
		result["demand_signal_namespace"] = string(*obj.DemandSignalNamespace)
	}

	if obj.ResourceName != nil {
		result["resource_name"] = string(*obj.ResourceName)
	}

	return result
}

func OccmCommittedCapacityLocationToMap(obj *oci_capacity_management.OccmCommittedCapacityLocation) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AvailabilityDomain != nil {
		result["availability_domain"] = string(*obj.AvailabilityDomain)
	}

	if obj.Region != nil {
		result["region"] = string(*obj.Region)
	}

	return result
}

func OccmDemandSignalDeliveryHoldingAvailabilitySummaryToMap(obj oci_capacity_management.OccmDemandSignalDeliveryHoldingAvailabilitySummary) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	if obj.Context != nil {
		result["context"] = []interface{}{OccmCommittedCapacityContextToMap(obj.Context)}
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

	if obj.ExpiryIntervalInDays != nil {
		result["expiry_interval_in_days"] = strconv.FormatInt(*obj.ExpiryIntervalInDays, 10)
	}

	if obj.HoldingQuantity != nil {
		result["holding_quantity"] = strconv.FormatInt(*obj.HoldingQuantity, 10)
	}

	if obj.SourceLocation != nil {
		result["source_location"] = []interface{}{OccmCommittedCapacityLocationToMap(obj.SourceLocation)}
	}

	if obj.SystemTags != nil {
		result["system_tags"] = tfresource.SystemTagsToMap(obj.SystemTags)
	}

	if obj.TimeAvailable != nil {
		result["time_available"] = obj.TimeAvailable.String()
	}

	if obj.TimeExpires != nil {
		result["time_expires"] = obj.TimeExpires.String()
	}

	if obj.TimeOciCommitted != nil {
		result["time_oci_committed"] = obj.TimeOciCommitted.String()
	}

	if obj.TimeUpdated != nil {
		result["time_updated"] = obj.TimeUpdated.String()
	}

	return result
}
