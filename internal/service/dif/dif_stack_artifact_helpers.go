// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package dif

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_dif "github.com/oracle/oci-go-sdk/v65/dif"
)

func addDifArtifactSchemas(resource *schema.Resource) {
	for field, definition := range difArtifactAidpArtifactsDetailSchema().Schema {
		if field != "instance_id" {
			resource.Schema["aidataplatform"].Elem.(*schema.Resource).Schema[field] = definition
		}
	}
	for field, definition := range difArtifactDataIntegrationArtifactsDetailSchema().Schema {
		if field != "instance_id" {
			resource.Schema["dataintegration"].Elem.(*schema.Resource).Schema[field] = definition
		}
	}
	for field, definition := range difArtifactEnterpriseAiArtifactsDetailSchema().Schema {
		if field != "instance_id" {
			resource.Schema["enterpriseai"].Elem.(*schema.Resource).Schema[field] = definition
		}
	}
	for field, definition := range difArtifactManagedKafkaArtifactsDetailSchema().Schema {
		if field != "instance_id" {
			resource.Schema["managedkafka"].Elem.(*schema.Resource).Schema[field] = definition
		}
	}
}

func difArtifactAdbConnectionDetailsSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"connection_identifier": {Type: schema.TypeString, Optional: true},
		"username":              {Type: schema.TypeString, Optional: true},
		"password_id":           {Type: schema.TypeString, Optional: true, Sensitive: true},
		"tns_alias":             {Type: schema.TypeString, Optional: true},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactAdbConnectionDetails(fieldKeyFormat string) (oci_dif.AdbConnectionDetails, error) {
	result := oci_dif.AdbConnectionDetails{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connection_identifier")); ok {
		converted := value.(string)
		result.ConnectionIdentifier = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "username")); ok {
		converted := value.(string)
		result.Username = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "password_id")); ok {
		converted := value.(string)
		result.PasswordId = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "tns_alias")); ok {
		converted := value.(string)
		result.TnsAlias = &converted
	}
	return result, nil
}

func difArtifactAidpArtifactsDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"instance_id":                  {Type: schema.TypeString, Optional: true},
		"manifest_object_storage_path": {Type: schema.TypeString, Optional: true},
		"workspaces":                   {Type: schema.TypeList, Optional: true, Elem: difArtifactAidpWorkspaceDetailSchema()},
		"catalogs":                     {Type: schema.TypeList, Optional: true, Elem: difArtifactAidpCatalogDetailSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToAidpArtifactsDetail(fieldKeyFormat string) (oci_dif.AidpArtifactsDetail, error) {
	result := oci_dif.AidpArtifactsDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		converted := value.(string)
		result.InstanceId = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "manifest_object_storage_path")); ok {
		converted := value.(string)
		result.ManifestObjectStoragePath = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "workspaces")); ok {
		values := terraformCollectionList(value)
		converted := make([]oci_dif.AidpWorkspaceDetail, len(values))
		for i := range values {
			item, err := s.mapToArtifactAidpWorkspaceDetail(fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "workspaces"), i))
			if err != nil {
				return result, err
			}
			converted[i] = item
		}
		result.Workspaces = converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "catalogs")); ok {
		values := terraformCollectionList(value)
		converted := make([]oci_dif.AidpCatalogDetail, len(values))
		for i := range values {
			item, err := s.mapToArtifactAidpCatalogDetail(fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "catalogs"), i))
			if err != nil {
				return result, err
			}
			converted[i] = item
		}
		result.Catalogs = converted
	}
	return result, nil
}

func difArtifactAidpCatalogConnectionDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"connection_properties": {Type: schema.TypeList, Required: true, MaxItems: 1, Elem: difArtifactAidpCatalogConnectionPropertiesSchema()},
		"dif_dependency":        {Type: schema.TypeList, Optional: true, MaxItems: 1, Elem: difArtifactDifDependencyDetailsSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactAidpCatalogConnectionDetail(fieldKeyFormat string) (oci_dif.AidpCatalogConnectionDetail, error) {
	result := oci_dif.AidpCatalogConnectionDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connection_properties")); ok {
		if values := value.([]interface{}); len(values) > 0 && values[0] != nil {
			converted, err := s.mapToArtifactAidpCatalogConnectionProperties(fmt.Sprintf("%s.0.%%s", fmt.Sprintf(fieldKeyFormat, "connection_properties")))
			if err != nil {
				return result, err
			}
			result.ConnectionProperties = &converted
		}
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dif_dependency")); ok {
		if values := value.([]interface{}); len(values) > 0 && values[0] != nil {
			converted, err := s.mapToDifDependencyDetails(fmt.Sprintf("%s.0.%%s", fmt.Sprintf(fieldKeyFormat, "dif_dependency")))
			if err != nil {
				return result, err
			}
			result.DifDependency = &converted
		}
	}
	return result, nil
}

func difArtifactAidpCatalogConnectionPropertiesSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"db_connection_profile":  {Type: schema.TypeString, Optional: true},
		"db_user_name":           {Type: schema.TypeString, Optional: true},
		"db_password_secret_id":  {Type: schema.TypeString, Optional: true, Sensitive: true},
		"private_workspace_name": {Type: schema.TypeString, Optional: true},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactAidpCatalogConnectionProperties(fieldKeyFormat string) (oci_dif.AidpCatalogConnectionProperties, error) {
	result := oci_dif.AidpCatalogConnectionProperties{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "db_connection_profile")); ok {
		result.DbConnectionProfile = oci_dif.AidpDbConnectionProfileEnum(value.(string))
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "db_user_name")); ok {
		converted := value.(string)
		result.DbUserName = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "db_password_secret_id")); ok {
		converted := value.(string)
		result.DbPasswordSecretId = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "private_workspace_name")); ok {
		converted := value.(string)
		result.PrivateWorkspaceName = &converted
	}
	return result, nil
}

func difArtifactAidpCatalogDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"catalog_name":       {Type: schema.TypeString, Required: true},
		"action":             {Type: schema.TypeString, Required: true},
		"catalog_type":       {Type: schema.TypeString, Optional: true},
		"source_type":        {Type: schema.TypeString, Optional: true},
		"connection_details": {Type: schema.TypeList, Optional: true, MaxItems: 1, Elem: difArtifactAidpCatalogConnectionDetailSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactAidpCatalogDetail(fieldKeyFormat string) (oci_dif.AidpCatalogDetail, error) {
	result := oci_dif.AidpCatalogDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "catalog_name")); ok {
		converted := value.(string)
		result.CatalogName = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "action")); ok {
		result.Action = oci_dif.WorkflowActionEnum(value.(string))
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "catalog_type")); ok {
		result.CatalogType = oci_dif.AidpCatalogTypeEnum(value.(string))
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "source_type")); ok {
		result.SourceType = oci_dif.AidpCatalogSourceTypeEnum(value.(string))
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connection_details")); ok {
		if values := value.([]interface{}); len(values) > 0 && values[0] != nil {
			converted, err := s.mapToArtifactAidpCatalogConnectionDetail(fmt.Sprintf("%s.0.%%s", fmt.Sprintf(fieldKeyFormat, "connection_details")))
			if err != nil {
				return result, err
			}
			result.ConnectionDetails = &converted
		}
	}
	return result, nil
}

func difArtifactAidpWorkspaceConfigDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"default_catalog_name": {Type: schema.TypeString, Optional: true},
		"network":              {Type: schema.TypeList, Optional: true, MaxItems: 1, Elem: difArtifactAidpWorkspaceNetworkDetailSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactAidpWorkspaceConfigDetail(fieldKeyFormat string) (oci_dif.AidpWorkspaceConfigDetail, error) {
	result := oci_dif.AidpWorkspaceConfigDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "default_catalog_name")); ok {
		converted := value.(string)
		result.DefaultCatalogName = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "network")); ok {
		if values := value.([]interface{}); len(values) > 0 && values[0] != nil {
			converted, err := s.mapToArtifactAidpWorkspaceNetworkDetail(fmt.Sprintf("%s.0.%%s", fmt.Sprintf(fieldKeyFormat, "network")))
			if err != nil {
				return result, err
			}
			result.Network = &converted
		}
	}
	return result, nil
}

func difArtifactAidpWorkspaceDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"name":                            {Type: schema.TypeString, Required: true},
		"action":                          {Type: schema.TypeString, Required: true},
		"env_configs_object_storage_path": {Type: schema.TypeString, Optional: true},
		"workspace_details":               {Type: schema.TypeList, Optional: true, MaxItems: 1, Elem: difArtifactAidpWorkspaceConfigDetailSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactAidpWorkspaceDetail(fieldKeyFormat string) (oci_dif.AidpWorkspaceDetail, error) {
	result := oci_dif.AidpWorkspaceDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "name")); ok {
		converted := value.(string)
		result.Name = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "action")); ok {
		result.Action = oci_dif.WorkflowActionEnum(value.(string))
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "env_configs_object_storage_path")); ok {
		converted := value.(string)
		result.EnvConfigsObjectStoragePath = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "workspace_details")); ok {
		if values := value.([]interface{}); len(values) > 0 && values[0] != nil {
			converted, err := s.mapToArtifactAidpWorkspaceConfigDetail(fmt.Sprintf("%s.0.%%s", fmt.Sprintf(fieldKeyFormat, "workspace_details")))
			if err != nil {
				return result, err
			}
			result.WorkspaceDetails = &converted
		}
	}
	return result, nil
}

func difArtifactAidpWorkspaceNetworkDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"subnet_id":    {Type: schema.TypeString, Optional: true},
		"nsg_ids":      {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}},
		"scan_details": {Type: schema.TypeList, Optional: true, Elem: difArtifactAidpWorkspaceScanDetailSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactAidpWorkspaceNetworkDetail(fieldKeyFormat string) (oci_dif.AidpWorkspaceNetworkDetail, error) {
	result := oci_dif.AidpWorkspaceNetworkDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "subnet_id")); ok {
		converted := value.(string)
		result.SubnetId = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "nsg_ids")); ok {
		values := terraformCollectionList(value)
		converted := make([]string, len(values))
		for i, item := range values {
			converted[i] = item.(string)
		}
		result.NsgIds = converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "scan_details")); ok {
		values := terraformCollectionList(value)
		converted := make([]oci_dif.AidpWorkspaceScanDetail, len(values))
		for i := range values {
			item, err := s.mapToArtifactAidpWorkspaceScanDetail(fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "scan_details"), i))
			if err != nil {
				return result, err
			}
			converted[i] = item
		}
		result.ScanDetails = converted
	}
	return result, nil
}

func difArtifactAidpWorkspaceScanDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"fqdn": {Type: schema.TypeString, Required: true},
		"port": {Type: schema.TypeString, Required: true},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactAidpWorkspaceScanDetail(fieldKeyFormat string) (oci_dif.AidpWorkspaceScanDetail, error) {
	result := oci_dif.AidpWorkspaceScanDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "fqdn")); ok {
		converted := value.(string)
		result.Fqdn = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "port")); ok {
		converted := value.(string)
		result.Port = &converted
	}
	return result, nil
}

func difArtifactDataAssetAdbDetailsSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"identifier":         {Type: schema.TypeString, Optional: true},
		"type":               {Type: schema.TypeString, Optional: true},
		"wallet_id":          {Type: schema.TypeString, Optional: true},
		"wallet_password_id": {Type: schema.TypeString, Optional: true, Sensitive: true},
		"default_connection": {Type: schema.TypeString, Optional: true},
		"connections":        {Type: schema.TypeList, Optional: true, Elem: difArtifactAdbConnectionDetailsSchema()},
		"dif_dependencies":   {Type: schema.TypeList, Optional: true, Elem: difArtifactDiDifDependencyDetailsSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactDataAssetAdbDetails(fieldKeyFormat string) (oci_dif.DataAssetAdbDetails, error) {
	result := oci_dif.DataAssetAdbDetails{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "identifier")); ok {
		converted := value.(string)
		result.Identifier = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "type")); ok {
		result.Type = oci_dif.DataIntegrationDataAssetAdbTypeEnum(value.(string))
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "wallet_id")); ok {
		converted := value.(string)
		result.WalletId = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "wallet_password_id")); ok {
		converted := value.(string)
		result.WalletPasswordId = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "default_connection")); ok {
		converted := value.(string)
		result.DefaultConnection = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connections")); ok {
		values := terraformCollectionList(value)
		converted := make([]oci_dif.AdbConnectionDetails, len(values))
		for i := range values {
			item, err := s.mapToArtifactAdbConnectionDetails(fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "connections"), i))
			if err != nil {
				return result, err
			}
			converted[i] = item
		}
		result.Connections = converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dif_dependencies")); ok {
		values := terraformCollectionList(value)
		converted := make([]oci_dif.DiDifDependencyDetails, len(values))
		for i := range values {
			item, err := s.mapToArtifactDiDifDependencyDetails(fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "dif_dependencies"), i))
			if err != nil {
				return result, err
			}
			converted[i] = item
		}
		result.DifDependencies = converted
	}
	return result, nil
}

func difArtifactDataAssetDetailsSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"adb":           {Type: schema.TypeList, Optional: true, Elem: difArtifactDataAssetAdbDetailsSchema()},
		"objectstorage": {Type: schema.TypeList, Optional: true, Elem: difArtifactDataAssetObjectStorageDetailsSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactDataAssetDetails(fieldKeyFormat string) (oci_dif.DataAssetDetails, error) {
	result := oci_dif.DataAssetDetails{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "adb")); ok {
		values := terraformCollectionList(value)
		converted := make([]oci_dif.DataAssetAdbDetails, len(values))
		for i := range values {
			item, err := s.mapToArtifactDataAssetAdbDetails(fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "adb"), i))
			if err != nil {
				return result, err
			}
			converted[i] = item
		}
		result.Adb = converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "objectstorage")); ok {
		values := terraformCollectionList(value)
		converted := make([]oci_dif.DataAssetObjectStorageDetails, len(values))
		for i := range values {
			item, err := s.mapToArtifactDataAssetObjectStorageDetails(fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "objectstorage"), i))
			if err != nil {
				return result, err
			}
			converted[i] = item
		}
		result.Objectstorage = converted
	}
	return result, nil
}

func difArtifactDataAssetObjectStorageDetailsSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"identifier":            {Type: schema.TypeString, Optional: true},
		"connection_identifier": {Type: schema.TypeString, Optional: true},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactDataAssetObjectStorageDetails(fieldKeyFormat string) (oci_dif.DataAssetObjectStorageDetails, error) {
	result := oci_dif.DataAssetObjectStorageDetails{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "identifier")); ok {
		converted := value.(string)
		result.Identifier = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connection_identifier")); ok {
		converted := value.(string)
		result.ConnectionIdentifier = &converted
	}
	return result, nil
}

func difArtifactDataIntegrationArtifactsDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"instance_id":           {Type: schema.TypeString, Optional: true},
		"import_request":        {Type: schema.TypeList, Optional: true, Elem: difArtifactDataIntegrationImportRequestDetailSchema()},
		"update_task_schedules": {Type: schema.TypeList, Optional: true, Elem: difArtifactDataIntegrationUpdateTaskScheduleDetailSchema()},
		"data_assets":           {Type: schema.TypeList, Optional: true, MaxItems: 1, Elem: difArtifactDataAssetDetailsSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToDataIntegrationArtifactsDetail(fieldKeyFormat string) (oci_dif.DataIntegrationArtifactsDetail, error) {
	result := oci_dif.DataIntegrationArtifactsDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		converted := value.(string)
		result.InstanceId = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "import_request")); ok {
		values := terraformCollectionList(value)
		converted := make([]oci_dif.DataIntegrationImportRequestDetail, len(values))
		for i := range values {
			item, err := s.mapToArtifactDataIntegrationImportRequestDetail(fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "import_request"), i))
			if err != nil {
				return result, err
			}
			converted[i] = item
		}
		result.ImportRequest = converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "update_task_schedules")); ok {
		values := terraformCollectionList(value)
		converted := make([]oci_dif.DataIntegrationUpdateTaskScheduleDetail, len(values))
		for i := range values {
			item, err := s.mapToArtifactDataIntegrationUpdateTaskScheduleDetail(fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "update_task_schedules"), i))
			if err != nil {
				return result, err
			}
			converted[i] = item
		}
		result.UpdateTaskSchedules = converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_assets")); ok {
		if values := value.([]interface{}); len(values) > 0 && values[0] != nil {
			converted, err := s.mapToArtifactDataAssetDetails(fmt.Sprintf("%s.0.%%s", fmt.Sprintf(fieldKeyFormat, "data_assets")))
			if err != nil {
				return result, err
			}
			result.DataAssets = &converted
		}
	}
	return result, nil
}

func difArtifactDataIntegrationImportConflictResolutionDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"import_conflict_resolution_type": {Type: schema.TypeString, Required: true},
		"duplicate_prefix":                {Type: schema.TypeString, Optional: true},
		"duplicate_suffix":                {Type: schema.TypeString, Optional: true},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactDataIntegrationImportConflictResolutionDetail(fieldKeyFormat string) (oci_dif.DataIntegrationImportConflictResolutionDetail, error) {
	result := oci_dif.DataIntegrationImportConflictResolutionDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "import_conflict_resolution_type")); ok {
		result.ImportConflictResolutionType = oci_dif.DataIntegrationImportConflictResolutionTypeEnum(value.(string))
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "duplicate_prefix")); ok {
		converted := value.(string)
		result.DuplicatePrefix = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "duplicate_suffix")); ok {
		converted := value.(string)
		result.DuplicateSuffix = &converted
	}
	return result, nil
}

func difArtifactDataIntegrationImportRequestDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"identifier":                         {Type: schema.TypeString, Required: true},
		"object_type":                        {Type: schema.TypeString, Required: true},
		"bucket_name":                        {Type: schema.TypeString, Required: true},
		"file_name":                          {Type: schema.TypeString, Required: true},
		"import_conflict_resolution":         {Type: schema.TypeList, Optional: true, MaxItems: 1, Elem: difArtifactDataIntegrationImportConflictResolutionDetailSchema()},
		"are_data_asset_references_included": {Type: schema.TypeBool, Optional: true},
		"backup_bucket_id":                   {Type: schema.TypeString, Optional: true},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactDataIntegrationImportRequestDetail(fieldKeyFormat string) (oci_dif.DataIntegrationImportRequestDetail, error) {
	result := oci_dif.DataIntegrationImportRequestDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "identifier")); ok {
		converted := value.(string)
		result.Identifier = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "object_type")); ok {
		result.ObjectType = oci_dif.DataIntegrationObjectTypeEnum(value.(string))
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "bucket_name")); ok {
		converted := value.(string)
		result.BucketName = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "file_name")); ok {
		converted := value.(string)
		result.FileName = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "import_conflict_resolution")); ok {
		if values := value.([]interface{}); len(values) > 0 && values[0] != nil {
			converted, err := s.mapToArtifactDataIntegrationImportConflictResolutionDetail(fmt.Sprintf("%s.0.%%s", fmt.Sprintf(fieldKeyFormat, "import_conflict_resolution")))
			if err != nil {
				return result, err
			}
			result.ImportConflictResolution = &converted
		}
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "are_data_asset_references_included")); ok {
		converted := value.(bool)
		result.AreDataAssetReferencesIncluded = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "backup_bucket_id")); ok {
		converted := value.(string)
		result.BackupBucketId = &converted
	}
	return result, nil
}

func difArtifactDataIntegrationUpdateTaskScheduleDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"identifier":               {Type: schema.TypeString, Required: true},
		"task_schedule_identifier": {Type: schema.TypeString, Required: true},
		"params":                   {Type: schema.TypeList, Required: true, Elem: difArtifactDataIntegrationUpdateTaskScheduleParamDetailSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactDataIntegrationUpdateTaskScheduleDetail(fieldKeyFormat string) (oci_dif.DataIntegrationUpdateTaskScheduleDetail, error) {
	result := oci_dif.DataIntegrationUpdateTaskScheduleDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "identifier")); ok {
		converted := value.(string)
		result.Identifier = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "task_schedule_identifier")); ok {
		converted := value.(string)
		result.TaskScheduleIdentifier = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "params")); ok {
		values := terraformCollectionList(value)
		converted := make([]oci_dif.DataIntegrationUpdateTaskScheduleParamDetail, len(values))
		for i := range values {
			item, err := s.mapToArtifactDataIntegrationUpdateTaskScheduleParamDetail(fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "params"), i))
			if err != nil {
				return result, err
			}
			converted[i] = item
		}
		result.Params = converted
	}
	return result, nil
}

func difArtifactDataIntegrationUpdateTaskScheduleParamDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"param_name":     {Type: schema.TypeString, Required: true},
		"param_value":    {Type: schema.TypeString, Optional: true},
		"dif_dependency": {Type: schema.TypeList, Optional: true, MaxItems: 1, Elem: difArtifactDifDependencyDetailsSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactDataIntegrationUpdateTaskScheduleParamDetail(fieldKeyFormat string) (oci_dif.DataIntegrationUpdateTaskScheduleParamDetail, error) {
	result := oci_dif.DataIntegrationUpdateTaskScheduleParamDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "param_name")); ok {
		converted := value.(string)
		result.ParamName = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "param_value")); ok {
		converted := value.(string)
		result.ParamValue = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dif_dependency")); ok {
		if values := value.([]interface{}); len(values) > 0 && values[0] != nil {
			converted, err := s.mapToDifDependencyDetails(fmt.Sprintf("%s.0.%%s", fmt.Sprintf(fieldKeyFormat, "dif_dependency")))
			if err != nil {
				return result, err
			}
			result.DifDependency = &converted
		}
	}
	return result, nil
}

func difArtifactDiDifDependencyDetailsSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"service_type":        {Type: schema.TypeString, Required: true},
		"service_instance_id": {Type: schema.TypeString, Optional: true},
		"service_id":          {Type: schema.TypeString, Optional: true},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactDiDifDependencyDetails(fieldKeyFormat string) (oci_dif.DiDifDependencyDetails, error) {
	result := oci_dif.DiDifDependencyDetails{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "service_type")); ok {
		converted := value.(string)
		result.ServiceType = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "service_instance_id")); ok {
		converted := value.(string)
		result.ServiceInstanceId = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "service_id")); ok {
		converted := value.(string)
		result.ServiceId = &converted
	}
	return result, nil
}

func difArtifactDifDependencyDetailsSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"service_type":        {Type: schema.TypeString, Required: true},
		"service_instance_id": {Type: schema.TypeString, Required: true},
	}}
}

func difArtifactEnterpriseAiArtifactApplicationDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"container_uri": {Type: schema.TypeString, Required: true},
		"tag":           {Type: schema.TypeString, Required: true},
	}}
}

func (s *DifStackResourceCrud) mapToArtifactEnterpriseAiArtifactApplicationDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiArtifactApplicationDetail, error) {
	result := oci_dif.EnterpriseAiArtifactApplicationDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "container_uri")); ok {
		converted := value.(string)
		result.ContainerUri = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "tag")); ok {
		converted := value.(string)
		result.Tag = &converted
	}
	return result, nil
}

func difArtifactEnterpriseAiArtifactsDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"instance_id":          {Type: schema.TypeString, Optional: true},
		"artifact_application": {Type: schema.TypeList, Optional: true, MaxItems: 1, Elem: difArtifactEnterpriseAiArtifactApplicationDetailSchema()},
	}}
}

func (s *DifStackResourceCrud) mapToEnterpriseAiArtifactsDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiArtifactsDetail, error) {
	result := oci_dif.EnterpriseAiArtifactsDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		converted := value.(string)
		result.InstanceId = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "artifact_application")); ok {
		if values := value.([]interface{}); len(values) > 0 && values[0] != nil {
			converted, err := s.mapToArtifactEnterpriseAiArtifactApplicationDetail(fmt.Sprintf("%s.0.%%s", fmt.Sprintf(fieldKeyFormat, "artifact_application")))
			if err != nil {
				return result, err
			}
			result.Application = &converted
		}
	}
	return result, nil
}

func difArtifactManagedKafkaArtifactsDetailSchema() *schema.Resource {
	return &schema.Resource{Schema: map[string]*schema.Schema{
		"instance_id":                  {Type: schema.TypeString, Optional: true},
		"artifact_object_storage_path": {Type: schema.TypeString, Optional: true},
	}}
}

func (s *DifStackResourceCrud) mapToManagedKafkaArtifactsDetail(fieldKeyFormat string) (oci_dif.ManagedKafkaArtifactsDetail, error) {
	result := oci_dif.ManagedKafkaArtifactsDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		converted := value.(string)
		result.InstanceId = &converted
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "artifact_object_storage_path")); ok {
		converted := value.(string)
		result.ArtifactObjectStoragePath = &converted
	}
	return result, nil
}
