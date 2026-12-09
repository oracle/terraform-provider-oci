// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package data_safe

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_data_safe "github.com/oracle/oci-go-sdk/v65/datasafe"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func DataSafeAuditTrailTrailDeviationsDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readDataSafeAuditTrailTrailDeviationsWithContext,
		Schema: map[string]*schema.Schema{
			"filter": tfresource.DataSourceFiltersSchema(),
			"audit_trail_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"deviation_type": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"target_database_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"trail_deviation_collection": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required

						// Optional

						// Computed
						"items": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required

									// Optional

									// Computed
									"deviation_items": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												// Required

												// Optional

												// Computed
												"audit_collection_start_time": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"audit_collection_start_time_sources": {
													Type:     schema.TypeList,
													Computed: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"auto_purge_sources": {
													Type:     schema.TypeList,
													Computed: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"can_update_last_archive_time_on_target": {
													Type:     schema.TypeBool,
													Computed: true,
												},
												"deviation_details": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"deviation_type": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"is_auto_purge_enabled": {
													Type:     schema.TypeBool,
													Computed: true,
												},
												"status": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"status_sources": {
													Type:     schema.TypeList,
													Computed: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"update_last_archive_time_sources": {
													Type:     schema.TypeList,
													Computed: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
											},
										},
									},
									"target_audit_trail_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"target_database_id": {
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

func readDataSafeAuditTrailTrailDeviationsWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &DataSafeAuditTrailTrailDeviationsDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DataSafeClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type DataSafeAuditTrailTrailDeviationsDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_data_safe.DataSafeClient
	Res    *oci_data_safe.ListTrailDeviationsResponse
}

func (s *DataSafeAuditTrailTrailDeviationsDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *DataSafeAuditTrailTrailDeviationsDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_data_safe.ListTrailDeviationsRequest{}

	if auditTrailId, ok := s.D.GetOkExists("audit_trail_id"); ok {
		tmp := auditTrailId.(string)
		request.AuditTrailId = &tmp
	}

	if deviationType, ok := s.D.GetOkExists("deviation_type"); ok {
		request.DeviationType = oci_data_safe.ListTrailDeviationsDeviationTypeEnum(deviationType.(string))
	}

	if targetDatabaseId, ok := s.D.GetOkExists("target_database_id"); ok {
		tmp := targetDatabaseId.(string)
		request.TargetDatabaseId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "data_safe")

	response, err := s.Client.ListTrailDeviations(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	request.Page = s.Res.OpcNextPage

	for request.Page != nil {
		listResponse, err := s.Client.ListTrailDeviations(ctx, request)
		if err != nil {
			return err
		}

		s.Res.Items = append(s.Res.Items, listResponse.Items...)
		request.Page = listResponse.OpcNextPage
	}

	return nil
}

func (s *DataSafeAuditTrailTrailDeviationsDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("DataSafeAuditTrailTrailDeviationsDataSource-", DataSafeAuditTrailTrailDeviationsDataSource(), s.D))
	resources := []map[string]interface{}{}
	auditTrailTrailDeviation := map[string]interface{}{}

	items := []interface{}{}
	for _, item := range s.Res.Items {
		items = append(items, TrailDeviationSummaryToMap(item))
	}
	auditTrailTrailDeviation["items"] = items

	if f, fOk := s.D.GetOkExists("filter"); fOk {
		items = tfresource.ApplyFiltersInCollection(f.(*schema.Set), items, DataSafeAuditTrailTrailDeviationsDataSource().Schema["trail_deviation_collection"].Elem.(*schema.Resource).Schema)
		auditTrailTrailDeviation["items"] = items
	}

	resources = append(resources, auditTrailTrailDeviation)
	if err := s.D.Set("trail_deviation_collection", resources); err != nil {
		return err
	}

	return nil
}

func TrailDeviationItemToMap(obj oci_data_safe.TrailDeviationItem) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AuditCollectionStartTime != nil {
		result["audit_collection_start_time"] = obj.AuditCollectionStartTime.String()
	}

	result["audit_collection_start_time_sources"] = obj.AuditCollectionStartTimeSources

	result["auto_purge_sources"] = obj.AutoPurgeSources

	if obj.CanUpdateLastArchiveTimeOnTarget != nil {
		result["can_update_last_archive_time_on_target"] = bool(*obj.CanUpdateLastArchiveTimeOnTarget)
	}

	if obj.DeviationDetails != nil {
		result["deviation_details"] = string(*obj.DeviationDetails)
	}

	result["deviation_type"] = string(obj.DeviationType)

	if obj.IsAutoPurgeEnabled != nil {
		result["is_auto_purge_enabled"] = bool(*obj.IsAutoPurgeEnabled)
	}

	result["status"] = string(obj.Status)

	result["status_sources"] = obj.StatusSources

	result["update_last_archive_time_sources"] = obj.UpdateLastArchiveTimeSources

	return result
}

func TrailDeviationSummaryToMap(obj oci_data_safe.TrailDeviationSummary) map[string]interface{} {
	result := map[string]interface{}{}

	deviationItems := []interface{}{}
	for _, item := range obj.DeviationItems {
		deviationItems = append(deviationItems, TrailDeviationItemToMap(item))
	}
	result["deviation_items"] = deviationItems

	if obj.TargetAuditTrailId != nil {
		result["target_audit_trail_id"] = string(*obj.TargetAuditTrailId)
	}

	if obj.TargetDatabaseId != nil {
		result["target_database_id"] = string(*obj.TargetDatabaseId)
	}

	return result
}
