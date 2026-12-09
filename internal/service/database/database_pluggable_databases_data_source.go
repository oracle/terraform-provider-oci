// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package database

import (
	"context"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	oci_database "github.com/oracle/oci-go-sdk/v65/database"
)

func DatabasePluggableDatabasesDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: readDatabasePluggableDatabasesWithContext,
		Schema: map[string]*schema.Schema{
			"filter": tfresource.DataSourceFiltersSchema(),
			"compartment_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"database_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"pdb_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"state": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"pluggable_databases": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     tfresource.GetDataSourceItemSchema(DatabasePluggableDatabaseResource()),
			},
		},
	}
}

func readDatabasePluggableDatabasesWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &DatabasePluggableDatabasesDataSourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DatabaseClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

type DatabasePluggableDatabasesDataSourceCrud struct {
	D      *schema.ResourceData
	Client *oci_database.DatabaseClient
	Res    *oci_database.ListPluggableDatabasesResponse
}

func (s *DatabasePluggableDatabasesDataSourceCrud) VoidState() {
	s.D.SetId("")
}

func (s *DatabasePluggableDatabasesDataSourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_database.ListPluggableDatabasesRequest{}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	if databaseId, ok := s.D.GetOkExists("database_id"); ok {
		tmp := databaseId.(string)
		request.DatabaseId = &tmp
	}

	if pdbName, ok := s.D.GetOkExists("pdb_name"); ok {
		tmp := pdbName.(string)
		request.PdbName = &tmp
	}

	if state, ok := s.D.GetOkExists("state"); ok {
		request.LifecycleState = oci_database.PluggableDatabaseSummaryLifecycleStateEnum(state.(string))
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(false, "database")

	response, err := s.Client.ListPluggableDatabases(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response
	request.Page = s.Res.OpcNextPage

	for request.Page != nil {
		listResponse, err := s.Client.ListPluggableDatabases(ctx, request)
		if err != nil {
			return err
		}

		s.Res.Items = append(s.Res.Items, listResponse.Items...)
		request.Page = listResponse.OpcNextPage
	}

	return nil
}

func (s *DatabasePluggableDatabasesDataSourceCrud) SetData() error {
	if s.Res == nil {
		return nil
	}

	s.D.SetId(tfresource.GenerateDataSourceHashID("DatabasePluggableDatabasesDataSource-", DatabasePluggableDatabasesDataSource(), s.D))
	resources := []map[string]interface{}{}

	for _, r := range s.Res.Items {
		pluggableDatabase := map[string]interface{}{}

		if r.CompartmentId != nil {
			pluggableDatabase["compartment_id"] = *r.CompartmentId
		}

		if r.ConnectionStrings != nil {
			pluggableDatabase["connection_strings"] = []interface{}{PluggableDatabaseConnectionStringsToMap(r.ConnectionStrings)}
		} else {
			pluggableDatabase["connection_strings"] = nil
		}

		if r.ContainerDatabaseId != nil {
			pluggableDatabase["container_database_id"] = *r.ContainerDatabaseId
		}

		if r.DefinedTags != nil {
			pluggableDatabase["defined_tags"] = tfresource.DefinedTagsToMap(r.DefinedTags)
		}

		pluggableDatabase["freeform_tags"] = r.FreeformTags

		if r.Id != nil {
			pluggableDatabase["id"] = *r.Id
		}

		if r.IsRestricted != nil {
			pluggableDatabase["is_restricted"] = *r.IsRestricted
		}

		if r.LifecycleDetails != nil {
			pluggableDatabase["lifecycle_details"] = *r.LifecycleDetails
		}

		pluggableDatabase["open_mode"] = r.OpenMode

		if r.PatchVersion != nil {
			pluggableDatabase["patch_version"] = *r.PatchVersion
		}

		if r.PdbName != nil {
			pluggableDatabase["pdb_name"] = *r.PdbName
		}

		pdbNodeLevelDetails := []interface{}{}
		for _, item := range r.PdbNodeLevelDetails {
			pdbNodeLevelDetails = append(pdbNodeLevelDetails, PluggableDatabaseNodeLevelDetailsToMap(item))
		}
		pluggableDatabase["pdb_node_level_details"] = pdbNodeLevelDetails

		if r.PluggableDatabaseManagementConfig != nil {
			pluggableDatabase["pluggable_database_management_config"] = []interface{}{PluggableDatabaseManagementConfigToMap(r.PluggableDatabaseManagementConfig)}
		} else {
			pluggableDatabase["pluggable_database_management_config"] = nil
		}

		if r.RefreshableCloneConfig != nil {
			pluggableDatabase["refreshable_clone_config"] = []interface{}{PluggableDatabaseRefreshableCloneConfigToMap(r.RefreshableCloneConfig)}
		} else {
			pluggableDatabase["refreshable_clone_config"] = nil
		}

		pluggableDatabase["state"] = r.LifecycleState

		if r.SystemTags != nil {
			pluggableDatabase["system_tags"] = tfresource.SystemTagsToMap(r.SystemTags)
		}

		if r.TimeCreated != nil {
			pluggableDatabase["time_created"] = r.TimeCreated.String()
		}

		if r.WorkloadIdentityConfig != nil {
			pluggableDatabase["workload_identity_config"] = []interface{}{WorkloadIdentityConfigDetailsToMap(r.WorkloadIdentityConfig)}
		} else {
			pluggableDatabase["workload_identity_config"] = nil
		}

		resources = append(resources, pluggableDatabase)
	}

	if f, fOk := s.D.GetOkExists("filter"); fOk {
		resources = tfresource.ApplyFilters(f.(*schema.Set), resources, DatabasePluggableDatabasesDataSource().Schema["pluggable_databases"].Elem.(*schema.Resource).Schema)
	}

	if err := s.D.Set("pluggable_databases", resources); err != nil {
		return err
	}

	return nil
}
