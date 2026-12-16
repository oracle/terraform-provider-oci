// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package fleet_software_update

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_fleet_software_update "github.com/oracle/oci-go-sdk/v65/fleetsoftwareupdate"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func FleetSoftwareUpdateReleaseVersionsDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readFleetSoftwareUpdateReleaseVersionsWithContext,
		Schema: map[string]*schema.Schema{
			"filter": tfresource.DataSourceFiltersSchema(),
			"major_family": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"version_type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"release_version_collection": {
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
									"display_name": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"is_latest": {
										Type:     schema.TypeBool,
										Computed: true,
									},
									"major_family": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"release_version_key": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"status": {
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

func readFleetSoftwareUpdateReleaseVersionsWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &FleetSoftwareUpdateReleaseVersionsDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).FleetSoftwareUpdateClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type FleetSoftwareUpdateReleaseVersionsDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_fleet_software_update.FleetSoftwareUpdateClient
	Res    *oci_fleet_software_update.ListReleaseVersionsResponse
}

func (s *FleetSoftwareUpdateReleaseVersionsDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *FleetSoftwareUpdateReleaseVersionsDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_fleet_software_update.ListReleaseVersionsRequest{}

	if majorFamily, ok := s.D.GetOkExists("major_family"); ok {
		tmp := majorFamily.(string)
		request.MajorFamily = &tmp
	}

	if versionType, ok := s.D.GetOkExists("version_type"); ok {
		request.VersionType = oci_fleet_software_update.ListReleaseVersionsVersionTypeEnum(versionType.(string))
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "fleet_software_update")

	response, err := s.Client.ListReleaseVersions(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	request.Page = s.Res.OpcNextPage

	for request.Page != nil {
		listResponse, err := s.Client.ListReleaseVersions(ctx, request)
		if err != nil {
			return err
		}

		s.Res.Items = append(s.Res.Items, listResponse.Items...)
		request.Page = listResponse.OpcNextPage
	}

	return nil
}

func (s *FleetSoftwareUpdateReleaseVersionsDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("FleetSoftwareUpdateReleaseVersionsDataSource-", FleetSoftwareUpdateReleaseVersionsDataSource(), s.D))
	resources := []map[string]interface{}{}
	releaseVersion := map[string]interface{}{}

	items := []interface{}{}
	for _, item := range s.Res.Items {
		items = append(items, ReleaseVersionSummaryToMap(item))
	}
	releaseVersion["items"] = items

	if f, fOk := s.D.GetOkExists("filter"); fOk {
		items = tfresource.ApplyFiltersInCollection(f.(*schema.Set), items, FleetSoftwareUpdateReleaseVersionsDataSource().Schema["release_version_collection"].Elem.(*schema.Resource).Schema)
		releaseVersion["items"] = items
	}

	resources = append(resources, releaseVersion)
	if err := s.D.Set("release_version_collection", resources); err != nil {
		return err
	}

	return nil
}

func ReleaseVersionSummaryToMap(obj oci_fleet_software_update.ReleaseVersionSummary) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	if obj.IsLatest != nil {
		result["is_latest"] = bool(*obj.IsLatest)
	}

	if obj.MajorFamily != nil {
		result["major_family"] = string(*obj.MajorFamily)
	}

	if obj.ReleaseVersionKey != nil {
		result["release_version_key"] = string(*obj.ReleaseVersionKey)
	}

	result["status"] = string(obj.Status)

	return result
}
