package bds

import (
	"fmt"

	oci_bds "github.com/oracle/oci-go-sdk/v65/bds"

	tf_export "github.com/oracle/terraform-provider-oci/internal/commonexport"
)

func init() {
	exportBdsBdsInstanceApiKeyHints.GetIdFn = getBdsBdsInstanceApiKeyId
	exportBdsBdsInstanceMetastoreConfigHints.GetIdFn = getBdsBdsInstanceMetastoreConfigId
	exportBdsBdsInstanceApiKeyHints.ProcessDiscoveredResourcesFn = processBdsInstanceApiKeys
	exportBdsBdsInstanceMetastoreConfigHints.ProcessDiscoveredResourcesFn = processBdsInstanceMetastoreConfigs
	exportBdsBdsInstanceIdentityConfigurationHints.ProcessDiscoveredResourcesFn = processBdsInstanceIdentityConfigurations
	exportBdsBdsInstanceResourcePrincipalConfigurationHints.GetIdFn = getBdsBdsInstanceResourcePrincipalConfigurationId
	exportBdsBdsInstanceNodeReplaceConfigurationHints.GetIdFn = getBdsBdsInstanceNodeReplaceConfigurationId
	exportBdsBdsInstanceNodeBackupConfigurationHints.GetIdFn = getBdsBdsInstanceNodeBackupConfigurationId
	exportBdsBdsInstanceIdentityConfigurationHints.GetIdFn = getBdsBdsInstanceIdentityConfigurationId
	exportBdsBdsInstanceBdsCertificateConfigurationHints.GetIdFn = getBdsBdsInstanceBdsCertificateConfigurationId
	exportBdsBdsInstanceBdsCapacityReservationConfigurationHints.GetIdFn = getBdsBdsInstanceBdsCapacityReservationConfigurationId
	exportBdsBdsInstanceNodeBackupConfigurationHints.ProcessDiscoveredResourcesFn = processBdsInstanceNodeBackupConfigurations
	exportBdsBdsInstanceNodeReplaceConfigurationHints.ProcessDiscoveredResourcesFn = processBdsInstanceNodeReplaceConfigurations
	tf_export.RegisterCompartmentGraphs("bds", bdsResourceGraph)
}

// Custom overrides for generating composite IDs within the resource discovery framework
func processBdsInstanceMetastoreConfigs(ctx *tf_export.ResourceDiscoveryContext, resources []*tf_export.OCIResource) ([]*tf_export.OCIResource, error) {
	for _, resource := range resources {
		if resource.Parent == nil {
			continue
		}
		metastoreConfigId := resource.Id
		bdsInstanceId := resource.Parent.Id
		resource.ImportId = GetBdsInstanceMetastoreConfigCompositeId(bdsInstanceId, metastoreConfigId)
	}
	return resources, nil
}

func processBdsInstanceApiKeys(ctx *tf_export.ResourceDiscoveryContext, resources []*tf_export.OCIResource) ([]*tf_export.OCIResource, error) {
	for _, resource := range resources {
		apiKeyId := resource.Id
		bdsInstanceId := resource.SourceAttributes["bds_instance_id"].(string)
		resource.ImportId = GetBdsInstanceApiKeyCompositeId(apiKeyId, bdsInstanceId)
	}
	return resources, nil
}
func processBdsInstanceIdentityConfigurations(ctx *tf_export.ResourceDiscoveryContext, resources []*tf_export.OCIResource) ([]*tf_export.OCIResource, error) {
	for _, resource := range resources {
		identityConfigurationId := resource.Id
		bdsInstanceId := resource.SourceAttributes["bds_instance_id"].(string)
		resource.ImportId = GetBdsInstanceIdentityConfigurationCompositeId(bdsInstanceId, identityConfigurationId)
	}
	return resources, nil
}

func processBdsInstanceNodeBackupConfigurations(ctx *tf_export.ResourceDiscoveryContext, resources []*tf_export.OCIResource) ([]*tf_export.OCIResource, error) {
	for _, resource := range resources {
		nodeBackupConfigurationId := resource.Id
		bdsInstanceId := resource.SourceAttributes["bds_instance_id"].(string)
		resource.ImportId = GetBdsInstanceNodeBackupConfigurationCompositeId(bdsInstanceId, nodeBackupConfigurationId)
	}
	return resources, nil
}

func processBdsInstanceNodeReplaceConfigurations(ctx *tf_export.ResourceDiscoveryContext, resources []*tf_export.OCIResource) ([]*tf_export.OCIResource, error) {
	for _, resource := range resources {
		nodeReplaceConfigurationId := resource.Id
		bdsInstanceId := resource.SourceAttributes["bds_instance_id"].(string)
		resource.ImportId = GetBdsInstanceNodeReplaceConfigurationCompositeId(bdsInstanceId, nodeReplaceConfigurationId)
	}
	return resources, nil
}

func getBdsBdsInstanceApiKeyId(resource *tf_export.OCIResource) (string, error) {

	apiKeyId, ok := resource.SourceAttributes["id"].(string)
	if !ok {
		return "", fmt.Errorf("[ERROR] unable to find apiKeyId for Bds BdsInstanceApiKey")
	}
	bdsInstanceId := resource.Parent.Id
	return GetBdsInstanceApiKeyCompositeId(apiKeyId, bdsInstanceId), nil
}

func getBdsBdsInstanceMetastoreConfigId(resource *tf_export.OCIResource) (string, error) {
	if resource.Parent == nil {
		return "", fmt.Errorf("[ERROR] missing parent for Bds BdsInstanceMetastoreConfig")
	}
	bdsInstanceId := resource.Parent.Id

	var metastoreConfigId string
	if v, ok := resource.SourceAttributes["id"].(string); ok && v != "" {
		metastoreConfigId = v
	} else if v2, ok2 := resource.SourceAttributes["metastore_config_id"].(string); ok2 && v2 != "" {
		metastoreConfigId = v2
	} else {
		metastoreConfigId = resource.Id
	}

	if metastoreConfigId == "" {
		return "", fmt.Errorf("[ERROR] unable to determine metastoreConfigId for Bds BdsInstanceMetastoreConfig")
	}
	return GetBdsInstanceMetastoreConfigCompositeId(bdsInstanceId, metastoreConfigId), nil
}

func getBdsBdsInstanceIdentityConfigurationId(resource *tf_export.OCIResource) (string, error) {

	bdsInstanceId := resource.Parent.Id
	identityConfigurationId, ok := resource.SourceAttributes["id"].(string)
	if !ok {
		return "", fmt.Errorf("[ERROR] unable to find identityConfigurationId for Bds BdsInstanceIdentityConfiguration")
	}
	return GetBdsInstanceIdentityConfigurationCompositeId(bdsInstanceId, identityConfigurationId), nil
}

func getBdsBdsInstanceResourcePrincipalConfigurationId(resource *tf_export.OCIResource) (string, error) {
	bdsInstanceId := resource.Parent.Id
	resourcePrincipalConfigurationId, ok := resource.SourceAttributes["resource_principal_configuration_id"].(string)
	if !ok {
		return "", fmt.Errorf("[ERROR] unable to find resourcePrincipalConfigurationId for Bds BdsInstanceResourcePrincipalConfiguration")
	}
	return GetBdsInstanceResourcePrincipalConfigurationCompositeId(bdsInstanceId, resourcePrincipalConfigurationId), nil
}
func getBdsBdsInstanceNodeReplaceConfigurationId(resource *tf_export.OCIResource) (string, error) {
	bdsInstanceId := resource.Parent.Id
	nodeReplaceConfigurationId, ok := resource.SourceAttributes["id"].(string)
	if !ok {
		return "", fmt.Errorf("[ERROR] unable to find nodeReplaceConfigurationId for Bds BdsInstanceNodeReplaceConfiguration")
	}
	return GetBdsInstanceNodeReplaceConfigurationCompositeId(bdsInstanceId, nodeReplaceConfigurationId), nil
}

func getBdsBdsInstanceNodeBackupConfigurationId(resource *tf_export.OCIResource) (string, error) {

	bdsInstanceId := resource.Parent.Id
	nodeBackupConfigurationId, ok := resource.SourceAttributes["id"].(string)
	if !ok {
		return "", fmt.Errorf("[ERROR] unable to find nodeBackupConfigurationId for Bds BdsInstanceNodeBackupConfiguration")
	}
	return GetBdsInstanceNodeBackupConfigurationCompositeId(bdsInstanceId, nodeBackupConfigurationId), nil
}

func getBdsBdsInstanceBdsCertificateConfigurationId(resource *tf_export.OCIResource) (string, error) {

	bdsCertificateConfigurationId, ok := resource.SourceAttributes["id"].(string)
	if !ok {
		return "", fmt.Errorf("[ERROR] unable to find bdsCertificateConfigurationId for Bds BdsInstanceBdsCertificateConfiguration")
	}
	bdsInstanceId := resource.Parent.Id
	return GetBdsInstanceBdsCertificateConfigurationCompositeId(bdsCertificateConfigurationId, bdsInstanceId), nil
}

func getBdsBdsInstanceBdsCapacityReservationConfigurationId(resource *tf_export.OCIResource) (string, error) {

	bdsCapacityReservationConfigurationId, ok := resource.SourceAttributes["id"].(string)
	if !ok {
		return "", fmt.Errorf("[ERROR] unable to find bdsCapacityReservationConfigurationId for Bds BdsInstanceBdsCapacityReservationConfiguration")
	}
	bdsInstanceId := resource.Parent.Id
	return GetBdsInstanceBdsCapacityReservationConfigurationCompositeId(bdsCapacityReservationConfigurationId, bdsInstanceId), nil
}

// Hints for discovering and exporting this resource to configuration and state files
var exportBdsBdsInstanceHints = &tf_export.TerraformResourceHints{
	ResourceClass:          "oci_bds_bds_instance",
	DatasourceClass:        "oci_bds_bds_instances",
	DatasourceItemsAttr:    "bds_instances",
	ResourceAbbreviation:   "bds_instance",
	RequireResourceRefresh: true,
	DiscoverableLifecycleStates: []string{
		string(oci_bds.BdsInstanceLifecycleStateActive),
	},
}

var exportBdsBdsInstanceApiKeyHints = &tf_export.TerraformResourceHints{
	ResourceClass:          "oci_bds_bds_instance_api_key",
	DatasourceClass:        "oci_bds_bds_instance_api_keys",
	DatasourceItemsAttr:    "bds_api_keys",
	ResourceAbbreviation:   "bds_instance_api_key",
	RequireResourceRefresh: true,
	DiscoverableLifecycleStates: []string{
		string(oci_bds.BdsApiKeyLifecycleStateActive),
	},
}

var exportBdsBdsInstanceMetastoreConfigHints = &tf_export.TerraformResourceHints{
	ResourceClass:          "oci_bds_bds_instance_metastore_config",
	DatasourceClass:        "oci_bds_bds_instance_metastore_configs",
	DatasourceItemsAttr:    "bds_metastore_configurations",
	ResourceAbbreviation:   "bds_instance_metastore_config",
	RequireResourceRefresh: true,
	DiscoverableLifecycleStates: []string{
		string(oci_bds.BdsMetastoreConfigurationLifecycleStateActive),
	},
}

var exportBdsBdsInstanceIdentityConfigurationHints = &tf_export.TerraformResourceHints{
	ResourceClass:          "oci_bds_bds_instance_identity_configuration",
	DatasourceClass:        "oci_bds_bds_instance_identity_configurations",
	DatasourceItemsAttr:    "identity_configurations",
	ResourceAbbreviation:   "bds_instance_identity_configuration",
	RequireResourceRefresh: true,
	DiscoverableLifecycleStates: []string{
		string(oci_bds.IdentityConfigurationLifecycleStateActive),
	},
}

var exportBdsBdsInstanceResourcePrincipalConfigurationHints = &tf_export.TerraformResourceHints{
	ResourceClass:          "oci_bds_bds_instance_resource_principal_configuration",
	DatasourceClass:        "oci_bds_bds_instance_resource_principal_configurations",
	DatasourceItemsAttr:    "resource_principal_configurations",
	ResourceAbbreviation:   "bds_instance_resource_principal_configuration",
	RequireResourceRefresh: true,
	DiscoverableLifecycleStates: []string{
		string(oci_bds.ResourcePrincipalConfigurationLifecycleStateActive),
	},
}

var exportBdsBdsInstanceNodeReplaceConfigurationHints = &tf_export.TerraformResourceHints{
	ResourceClass:          "oci_bds_bds_instance_node_replace_configuration",
	DatasourceClass:        "oci_bds_bds_instance_node_replace_configurations",
	DatasourceItemsAttr:    "node_replace_configurations",
	ResourceAbbreviation:   "bds_instance_node_replace_configuration",
	RequireResourceRefresh: true,
	DiscoverableLifecycleStates: []string{
		string(oci_bds.NodeReplaceConfigurationLifecycleStateActive),
	},
}

var exportBdsBdsInstanceNodeBackupConfigurationHints = &tf_export.TerraformResourceHints{
	ResourceClass:          "oci_bds_bds_instance_node_backup_configuration",
	DatasourceClass:        "oci_bds_bds_instance_node_backup_configurations",
	DatasourceItemsAttr:    "node_backup_configurations",
	ResourceAbbreviation:   "bds_instance_node_backup_configuration",
	RequireResourceRefresh: true,
	DiscoverableLifecycleStates: []string{
		string(oci_bds.NodeBackupConfigurationLifecycleStateActive),
	},
}

var exportBdsBdsInstanceBdsCertificateConfigurationHints = &tf_export.TerraformResourceHints{
	ResourceClass:        "oci_bds_bds_instance_bds_certificate_configuration",
	DatasourceClass:      "oci_bds_bds_instance_bds_certificate_configurations",
	DatasourceItemsAttr:  "bds_certificate_configurations",
	ResourceAbbreviation: "bds_instance_bds_certificate_configuration",
	DiscoverableLifecycleStates: []string{
		// BDS certificate configurations use BdsCertificateConfigurationLifecycleStateEnum (not a nested enum).
		// Limit discovery to configurations that are usable.
		string(oci_bds.BdsCertificateConfigurationLifecycleStateActive),
	},
}

var exportBdsBdsInstanceBdsCapacityReservationConfigurationHints = &tf_export.TerraformResourceHints{
	ResourceClass:          "oci_bds_bds_instance_bds_capacity_reservation_configuration",
	DatasourceClass:        "oci_bds_bds_instance_bds_capacity_reservation_configurations",
	DatasourceItemsAttr:    "bds_capacity_reservation_configuration_collection",
	IsDatasourceCollection: true,
	ResourceAbbreviation:   "bds_instance_bds_capacity_reservation_configuration",
	RequireResourceRefresh: true,
	DiscoverableLifecycleStates: []string{
		string(oci_bds.BdsCapacityReservationConfigurationLifecycleStateActive),
	},
}

var exportBdsBdsCapacityReservationHints = &tf_export.TerraformResourceHints{
	ResourceClass:          "oci_bds_bds_capacity_reservation",
	DatasourceClass:        "oci_bds_bds_capacity_reservations",
	DatasourceItemsAttr:    "bds_capacity_reservation_collection",
	IsDatasourceCollection: true,
	ResourceAbbreviation:   "bds_capacity_reservation",
	RequireResourceRefresh: true,
	DiscoverableLifecycleStates: []string{
		string(oci_bds.BdsCapacityReservationLifecycleStateActive),
	},
}

var bdsResourceGraph = tf_export.TerraformResourceGraph{
	"oci_identity_compartment": {
		{TerraformResourceHints: exportBdsBdsInstanceHints},
		{TerraformResourceHints: exportBdsBdsCapacityReservationHints},
	},
	"oci_bds_bds_instance": {
		{
			TerraformResourceHints: exportBdsBdsInstanceApiKeyHints,
			DatasourceQueryParams: map[string]string{
				"bds_instance_id": "id",
			},
		},
		{
			TerraformResourceHints: exportBdsBdsInstanceBdsCapacityReservationConfigurationHints,
			DatasourceQueryParams: map[string]string{
				"bds_instance_id": "id",
			},
		},
		{
			TerraformResourceHints: exportBdsBdsInstanceBdsCertificateConfigurationHints,
			DatasourceQueryParams: map[string]string{
				"bds_instance_id": "id",
			},
		},
		{
			TerraformResourceHints: exportBdsBdsInstanceIdentityConfigurationHints,
			DatasourceQueryParams: map[string]string{
				"bds_instance_id": "id",
			},
		},
		{
			TerraformResourceHints: exportBdsBdsInstanceMetastoreConfigHints,
			DatasourceQueryParams: map[string]string{
				"bds_instance_id": "id",
			},
		},
		{
			TerraformResourceHints: exportBdsBdsInstanceNodeBackupConfigurationHints,
			DatasourceQueryParams: map[string]string{
				"bds_instance_id": "id",
			},
		},
		{
			TerraformResourceHints: exportBdsBdsInstanceNodeReplaceConfigurationHints,
			DatasourceQueryParams: map[string]string{
				"bds_instance_id": "id",
			},
		},
	},
}
