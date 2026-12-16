// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package integrationtest

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/oracle/terraform-provider-oci/httpreplay"
	"github.com/oracle/terraform-provider-oci/internal/acctest"
	tf_client "github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/resourcediscovery"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
	"github.com/oracle/terraform-provider-oci/internal/utils"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/oracle/oci-go-sdk/v65/common"
	oci_opensearch "github.com/oracle/oci-go-sdk/v65/opensearch"
)

var (
	OpensearchOpensearchClusterLoggingConfigRepresentation = map[string]interface{}{
		"open_search_logging_config": acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterLoggingConfigOpenSearchLoggingConfigRepresentation},
	}
	OpensearchOpensearchClusterLoggingConfigOpenSearchLoggingConfigRepresentation = map[string]interface{}{
		"log_retention_days": acctest.Representation{RepType: acctest.Required, Create: `10`, Update: `11`},
	}
	OpensearchOpensearchClusterRequiredOnlyResource = OpensearchOpensearchClusterResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Required, acctest.Create, OpensearchOpensearchClusterRepresentation)

	OpensearchOpensearchClusterResourceConfig = OpensearchOpensearchClusterResourceDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Update, OpensearchOpensearchClusterRepresentationWithEnforcingSecurityMode)

	OpensearchOpensearchClusterSingularDataSourceRepresentation = map[string]interface{}{
		"opensearch_cluster_id": acctest.Representation{RepType: acctest.Required, Create: `${oci_opensearch_opensearch_cluster.test_opensearch_cluster.id}`},
	}

	OpensearchOpensearchClusterDataSourceRepresentation = map[string]interface{}{
		"compartment_id": acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"display_name":   acctest.Representation{RepType: acctest.Optional, Create: `tf_provider_cluster_updated`, Update: `tf_provider_cluster_updated`},
		"id":             acctest.Representation{RepType: acctest.Optional, Create: `${oci_opensearch_opensearch_cluster.test_opensearch_cluster.id}`},
		"state":          acctest.Representation{RepType: acctest.Optional, Create: `ACTIVE`},
		"filter":         acctest.RepresentationGroup{RepType: acctest.Required, Group: OpensearchOpensearchClusterDataSourceFilterRepresentation},
	}
	OpensearchOpensearchClusterDataSourceFilterRepresentation = map[string]interface{}{
		"name":   acctest.Representation{RepType: acctest.Required, Create: `id`},
		"values": acctest.Representation{RepType: acctest.Required, Create: []string{`${oci_opensearch_opensearch_cluster.test_opensearch_cluster.id}`}},
	}

	OpensearchOpensearchClusterCertificatesRepresentation = map[string]interface{}{
		"certificate_config":                 acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterCertificateConfigRepresentation},
		"coordinator_node_host_shape":        acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"opendashboard_node_host_shape":      acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"master_node_host_shape":             acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"data_node_host_shape":               acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"search_node_host_shape":             acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"search_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"search_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"search_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `2`},
		"search_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"search_node_storage_gb":             acctest.Representation{RepType: acctest.Required, Create: `50`},
		"ml_node_host_shape":                 acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"ml_node_count":                      acctest.Representation{RepType: acctest.Required, Create: `1`},
		"ml_node_host_memory_gb":             acctest.Representation{RepType: acctest.Required, Create: `20`},
		"ml_node_host_ocpu_count":            acctest.Representation{RepType: acctest.Required, Create: `2`},
		"ml_node_host_type":                  acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"ml_node_storage_gb":                 acctest.Representation{RepType: acctest.Required, Create: `50`},
		"coordinator_node_count":             acctest.Representation{RepType: acctest.Optional, Create: `1`},
		"coordinator_node_host_memory_gb":    acctest.Representation{RepType: acctest.Optional, Create: `20`},
		"coordinator_node_host_ocpu_count":   acctest.Representation{RepType: acctest.Optional, Create: `2`},
		"coordinator_node_host_type":         acctest.Representation{RepType: acctest.Optional, Create: `FLEX`},
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`, Update: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`, Update: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `ENFORCING`},
		"security_master_user_name":          acctest.Representation{RepType: acctest.Optional, Create: `${oci_identity_user.test_user.name}`},
		"security_master_user_password_hash": acctest.Representation{RepType: acctest.Optional, Create: `securityMasterUserPasswordHash2`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterRepresentation = map[string]interface{}{
		"logging_config":                     acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterLoggingConfigRepresentation},
		"coordinator_node_host_shape":        acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"opendashboard_node_host_shape":      acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"master_node_host_shape":             acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"data_node_host_shape":               acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"search_node_host_shape":             acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"search_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"search_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"search_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `2`},
		"search_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"search_node_storage_gb":             acctest.Representation{RepType: acctest.Required, Create: `50`},
		"ml_node_host_shape":                 acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"ml_node_count":                      acctest.Representation{RepType: acctest.Required, Create: `1`},
		"ml_node_host_memory_gb":             acctest.Representation{RepType: acctest.Required, Create: `20`},
		"ml_node_host_ocpu_count":            acctest.Representation{RepType: acctest.Required, Create: `2`},
		"ml_node_host_type":                  acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"ml_node_storage_gb":                 acctest.Representation{RepType: acctest.Required, Create: `50`},
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"coordinator_node_count":             acctest.Representation{RepType: acctest.Optional, Create: `1`},
		"coordinator_node_host_memory_gb":    acctest.Representation{RepType: acctest.Optional, Create: `20`},
		"coordinator_node_host_ocpu_count":   acctest.Representation{RepType: acctest.Optional, Create: `2`},
		"coordinator_node_host_type":         acctest.Representation{RepType: acctest.Optional, Create: `FLEX`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`, Update: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`, Update: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`, Update: `ENFORCING`},
		"security_master_user_name":          acctest.Representation{RepType: acctest.Optional, Update: `${oci_identity_user.test_user.name}`},
		"security_master_user_password_hash": acctest.Representation{RepType: acctest.Optional, Update: `securityMasterUserPasswordHash2`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterRepresentationSAUpdate = map[string]interface{}{
		"security_attributes":                acctest.Representation{RepType: acctest.Required, Create: map[string]string{"jai-test.test.mode": "enforce", "jai-test.test.value": "oldVal1"}},
		"search_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"search_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"search_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `2`},
		"search_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"search_node_storage_gb":             acctest.Representation{RepType: acctest.Required, Create: `50`},
		"ml_node_count":                      acctest.Representation{RepType: acctest.Required, Create: `1`},
		"ml_node_host_memory_gb":             acctest.Representation{RepType: acctest.Required, Create: `20`},
		"ml_node_host_ocpu_count":            acctest.Representation{RepType: acctest.Required, Create: `2`},
		"ml_node_host_type":                  acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"ml_node_storage_gb":                 acctest.Representation{RepType: acctest.Required, Create: `50`},
		"coordinator_node_count":             acctest.Representation{RepType: acctest.Optional, Create: `1`},
		"coordinator_node_host_memory_gb":    acctest.Representation{RepType: acctest.Optional, Create: `20`},
		"coordinator_node_host_ocpu_count":   acctest.Representation{RepType: acctest.Optional, Create: `2`},
		"coordinator_node_host_type":         acctest.Representation{RepType: acctest.Optional, Create: `FLEX`},
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Required, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`, Update: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`, Update: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`, Update: `ENFORCING`},
		"security_master_user_name":          acctest.Representation{RepType: acctest.Optional, Update: `testuser`},
		"security_master_user_password_hash": acctest.Representation{RepType: acctest.Optional, Update: `securityMasterUserPasswordHash2`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterRepresentation2 = map[string]interface{}{
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"inbound_cluster_ids":                acctest.Representation{RepType: acctest.Optional, Update: []string{`${oci_opensearch_opensearch_cluster.test_opensearch_cluster_inbound.id}`}},
		"configure_outbound_cluster_trigger": acctest.Representation{RepType: acctest.Optional, Create: `0`, Update: `1`},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"freeform_tags":                      acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"bar-key": "value"}},
		"system_tags":                        acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"sys-namespace.tag-key": "value"}},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterRepresentation4 = map[string]interface{}{
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"configure_outbound_cluster_trigger": acctest.Representation{RepType: acctest.Optional, Create: `0`, Update: `1`},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"freeform_tags":                      acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"bar-key": "value"}},
		"system_tags":                        acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"sys-namespace.tag-key": "value"}},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterRepresentation3 = map[string]interface{}{
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"outbound_cluster_config":            acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterOutboundClusterConfigRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"freeform_tags":                      acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"bar-key": "value"}},
		"system_tags":                        acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"sys-namespace.tag-key": "value"}},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterRepresentationWithEnforcingSecurityMode = map[string]interface{}{
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"coordinator_node_count":             acctest.Representation{RepType: acctest.Optional, Create: `1`},
		"coordinator_node_host_memory_gb":    acctest.Representation{RepType: acctest.Optional, Create: `20`},
		"coordinator_node_host_ocpu_count":   acctest.Representation{RepType: acctest.Optional, Create: `2`},
		"coordinator_node_host_type":         acctest.Representation{RepType: acctest.Optional, Create: `FLEX`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"freeform_tags":                      acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"bar-key": "value"}},
		"system_tags":                        acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"sys-namespace.tag-key": "value"}},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`, Update: `ENFORCING`},
		"security_master_user_name":          acctest.Representation{RepType: acctest.Optional, Update: `${oci_identity_user.test_user.name}`},
		"security_master_user_password_hash": acctest.Representation{RepType: acctest.Optional, Update: `securityMasterUserPasswordHash2`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}
	OpensearchOpensearchClusterSecurityMasterUserAuthPasswordDetailsRepresentation = map[string]interface{}{
		"source_type":     acctest.Representation{RepType: acctest.Required, Create: `PLAIN_PASSWORD`, Update: `OCI_VAULT_SECRET`},
		"plain_password":  acctest.Representation{RepType: acctest.Required, Create: `P@ssw0rd123`},
		"vault_secret_id": acctest.Representation{RepType: acctest.Required, Update: `${var.vault_secret_id}`},
	}
	OpensearchOpensearchClusterSecurityMasterUserAuthUserDetailsRepresentation = map[string]interface{}{
		"password_details": acctest.RepresentationGroup{RepType: acctest.Required, Group: OpensearchOpensearchClusterSecurityMasterUserAuthPasswordDetailsRepresentation},
		"username":         acctest.Representation{RepType: acctest.Required, Create: `testuser`},
	}
	OpensearchOpensearchClusterSecurityMasterUserAuthRepresentation = map[string]interface{}{
		"user_details": acctest.RepresentationGroup{RepType: acctest.Required, Group: OpensearchOpensearchClusterSecurityMasterUserAuthUserDetailsRepresentation},
	}
	OpensearchOpensearchClusterSecurityMasterUserAuthCreateRepresentation = acctest.RepresentationCopyWithNewProperties(
		acctest.RepresentationCopyWithRemovedProperties(
			OpensearchOpensearchClusterRepresentation,
			[]string{"security_master_user_name", "security_master_user_password_hash"},
		),
		map[string]interface{}{
			"display_name":                      acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_auth_details`, Update: `tf_provider_cluster_auth_details`},
			"security_master_user_auth_details": acctest.RepresentationGroup{RepType: acctest.Required, Group: OpensearchOpensearchClusterSecurityMasterUserAuthRepresentation},
			"security_mode":                     acctest.Representation{RepType: acctest.Required, Create: `ENFORCING`, Update: `ENFORCING`},
		},
	)
	OpensearchOpensearchClusterSecurityMasterUserAuthUpdateRepresentation = acctest.GetRepresentationCopyWithMultipleRemovedProperties(
		[]string{"security_master_user_auth_details.user_details.password_details.plain_password"},
		OpensearchOpensearchClusterSecurityMasterUserAuthCreateRepresentation,
	)
	OpensearchOpensearchClusterCertificateConfigRepresentation = map[string]interface{}{
		"cluster_certificate_mode":             acctest.Representation{RepType: acctest.Optional, Update: `OCI_CERTIFICATES_SERVICE`},
		"dashboard_certificate_mode":           acctest.Representation{RepType: acctest.Optional, Update: `OCI_CERTIFICATES_SERVICE`},
		"open_search_api_certificate_id":       acctest.Representation{RepType: acctest.Optional, Update: `${data.oci_certificates_management_certificates.existing.certificate_collection[0].items[0].id}`},
		"open_search_dashboard_certificate_id": acctest.Representation{RepType: acctest.Optional, Update: `${data.oci_certificates_management_certificates.existing.certificate_collection[0].items[0].id}`},
	}
	OpensearchOpensearchClusterMaintenanceDetailsRepresentation = map[string]interface{}{
		"notification_email_ids": acctest.Representation{RepType: acctest.Optional, Create: []string{`test@example.com`}, Update: []string{`test@example.com`}},
	}
	OpensearchOpensearchClusterOutboundClusterConfigRepresentation = map[string]interface{}{
		"is_enabled":        acctest.Representation{RepType: acctest.Required, Update: `true`},
		"outbound_clusters": acctest.RepresentationGroup{RepType: acctest.Required, Group: OpensearchOpensearchClusterOutboundClusterConfigOutboundRepresentation},
	}

	OpensearchOpensearchClusterHorizontalResizeRepresentation = map[string]interface{}{
		"logging_config":                     acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterLoggingConfigRepresentation},
		"coordinator_node_host_shape":        acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"opendashboard_node_host_shape":      acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"master_node_host_shape":             acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"data_node_host_shape":               acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"search_node_host_shape":             acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"ml_node_host_shape":                 acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"search_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`, Update: `2`},
		"search_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"search_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `2`},
		"search_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"search_node_storage_gb":             acctest.Representation{RepType: acctest.Required, Create: `50`},
		"ml_node_count":                      acctest.Representation{RepType: acctest.Required, Create: `1`, Update: `2`},
		"ml_node_host_memory_gb":             acctest.Representation{RepType: acctest.Required, Create: `20`},
		"ml_node_host_ocpu_count":            acctest.Representation{RepType: acctest.Required, Create: `2`},
		"ml_node_host_type":                  acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"ml_node_storage_gb":                 acctest.Representation{RepType: acctest.Required, Create: `50`},
		"coordinator_node_count":             acctest.Representation{RepType: acctest.Optional, Create: `1`},
		"coordinator_node_host_memory_gb":    acctest.Representation{RepType: acctest.Optional, Create: `20`},
		"coordinator_node_host_ocpu_count":   acctest.Representation{RepType: acctest.Optional, Create: `2`},
		"coordinator_node_host_type":         acctest.Representation{RepType: acctest.Optional, Create: `FLEX`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`, Update: `2`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`, Update: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`, Update: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		//"freeform_tags":                      acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"bar-key": "value"}, Update: map[string]string{"Department": "Accounting"}},
		//"system_tags":                        acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"sys-namespace.tag-key": "value"}, Update: map[string]string{"sys-namespace.tag-key": "updatedValue"}},
		"security_mode": acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":     acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterTagsAfterHorizontalResizeRepresentation = map[string]interface{}{
		"logging_config":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterLoggingConfigRepresentation},
		"coordinator_node_host_shape":   acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"opendashboard_node_host_shape": acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"master_node_host_shape":        acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"data_node_host_shape":          acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"search_node_host_shape":        acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"ml_node_host_shape":            acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"maintenance_details":           acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		// Keep counts equal to current state (2) so no new resize is triggered
		"search_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`, Update: `2`},
		"search_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"search_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `2`},
		"search_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"search_node_storage_gb":             acctest.Representation{RepType: acctest.Required, Create: `50`},
		"ml_node_count":                      acctest.Representation{RepType: acctest.Required, Create: `1`, Update: `2`},
		"ml_node_host_memory_gb":             acctest.Representation{RepType: acctest.Required, Create: `20`},
		"ml_node_host_ocpu_count":            acctest.Representation{RepType: acctest.Required, Create: `2`},
		"ml_node_host_type":                  acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"ml_node_storage_gb":                 acctest.Representation{RepType: acctest.Required, Create: `50`},
		"coordinator_node_count":             acctest.Representation{RepType: acctest.Optional, Create: `1`},
		"coordinator_node_host_memory_gb":    acctest.Representation{RepType: acctest.Optional, Create: `20`},
		"coordinator_node_host_ocpu_count":   acctest.Representation{RepType: acctest.Optional, Create: `2`},
		"coordinator_node_host_type":         acctest.Representation{RepType: acctest.Optional, Create: `FLEX`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`, Update: `2`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`, Update: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`, Update: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		// Apply only freeform_tags here (after resize has completed)
		"freeform_tags": acctest.Representation{RepType: acctest.Optional, Update: map[string]string{"Department": "Accounting"}},
		"security_mode": acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":     acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterVerticalResizeRepresentation = map[string]interface{}{
		"logging_config":                     acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterLoggingConfigRepresentation},
		"coordinator_node_host_shape":        acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`, Update: `VM.Standard.E4.Flex`},
		"opendashboard_node_host_shape":      acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`, Update: `VM.Standard.E4.Flex`},
		"master_node_host_shape":             acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`, Update: `VM.Standard.E4.Flex`},
		"data_node_host_shape":               acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`, Update: `VM.Standard.E4.Flex`},
		"search_node_host_shape":             acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`, Update: `VM.Standard.E4.Flex`},
		"ml_node_host_shape":                 acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`, Update: `VM.Standard.E4.Flex`},
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"search_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`, Update: `2`},
		"search_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"search_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `2`},
		"search_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"search_node_storage_gb":             acctest.Representation{RepType: acctest.Required, Create: `50`},
		"ml_node_count":                      acctest.Representation{RepType: acctest.Required, Create: `1`, Update: `2`},
		"ml_node_host_memory_gb":             acctest.Representation{RepType: acctest.Required, Create: `20`},
		"ml_node_host_ocpu_count":            acctest.Representation{RepType: acctest.Required, Create: `2`},
		"ml_node_host_type":                  acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"ml_node_storage_gb":                 acctest.Representation{RepType: acctest.Required, Create: `50`},
		"coordinator_node_count":             acctest.Representation{RepType: acctest.Optional, Create: `1`},
		"coordinator_node_host_memory_gb":    acctest.Representation{RepType: acctest.Optional, Create: `20`, Update: `40`},
		"coordinator_node_host_ocpu_count":   acctest.Representation{RepType: acctest.Optional, Create: `2`, Update: `4`},
		"coordinator_node_host_type":         acctest.Representation{RepType: acctest.Optional, Create: `FLEX`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`, Update: `2`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`, Update: `40`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`, Update: `4`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`, Update: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`, Update: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		//"freeform_tags":                      acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"bar-key": "value"}, Update: map[string]string{"Department": "Accounting"}},
		//"system_tags":                        acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"sys-namespace.tag-key": "value"}, Update: map[string]string{"sys-namespace.tag-key": "updatedValue"}},
		"security_mode": acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":     acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterDataSourceRepresentation2 = map[string]interface{}{
		"opendashboard_node_host_shape":      acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"master_node_host_shape":             acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"data_node_host_shape":               acctest.Representation{RepType: acctest.Optional, Create: `VM.Standard.E3.Flex`},
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"coordinator_node_count":             acctest.Representation{RepType: acctest.Optional, Create: `1`},
		"coordinator_node_host_memory_gb":    acctest.Representation{RepType: acctest.Optional, Create: `20`},
		"coordinator_node_host_ocpu_count":   acctest.Representation{RepType: acctest.Optional, Create: `2`},
		"coordinator_node_host_type":         acctest.Representation{RepType: acctest.Optional, Create: `FLEX`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`, Update: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`, Update: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`, Update: `ENFORCING`},
		"security_master_user_name":          acctest.Representation{RepType: acctest.Optional, Update: `${oci_identity_user.test_user.name}`},
		"security_master_user_password_hash": acctest.Representation{RepType: acctest.Optional, Update: `securityMasterUserPasswordHash2`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	ignoreOpenSearchSystemTagsChangesRep = map[string]interface{}{
		"ignore_changes": acctest.Representation{RepType: acctest.Required, Create: []string{`system_tags`, `defined_tags`}},
	}
	OpensearchOpensearchClusterOutboundClusterConfigOutboundRepresentation = map[string]interface{}{
		"display_name":        acctest.Representation{RepType: acctest.Required, Update: `remote-cluster1`},
		"seed_cluster_id":     acctest.Representation{RepType: acctest.Required, Update: `${oci_opensearch_opensearch_cluster.test_opensearch_cluster_outbound.id}`},
		"is_skip_unavailable": acctest.Representation{RepType: acctest.Optional, Update: `true`},
		"ping_schedule":       acctest.Representation{RepType: acctest.Optional, Update: `30s`},
	}

	OpensearchOpensearchClusterUpgradeBeforeRepresentation = map[string]interface{}{
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`, Update: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `1.2.4`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"system_tags":                        acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"sys-namespace.tag-key": "value"}, Update: map[string]string{"sys-namespace.tag-key": "updatedValue"}},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterUpgradeAfterRepresentation = map[string]interface{}{
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"upgrade_major_version_trigger":      acctest.Representation{RepType: acctest.Optional, Create: `0`, Update: `1`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`, Update: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.15.0`, Update: `2.15.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"freeform_tags":                      acctest.Representation{RepType: acctest.Optional, Update: map[string]string{"Department": "Accounting"}},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterRepresentationRemoveCCS = map[string]interface{}{
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_updated`, Update: `tf_provider_cluster_updated`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"freeform_tags":                      acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"bar-key": "value"}},
		"system_tags":                        acctest.Representation{RepType: acctest.Optional, Create: map[string]string{"sys-namespace.tag-key": "value"}},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	// Reuse the minimal non-CCS cluster shape so this test does not exercise
	// unrelated search, ML, coordinator, tag, or security updates.
	OpensearchOpensearchClusterNsgIdRepresentation = acctest.RepresentationCopyWithNewProperties(
		acctest.RepresentationCopyWithRemovedProperties(OpensearchOpensearchClusterRepresentationRemoveCCS, []string{"freeform_tags", "system_tags"}),
		map[string]interface{}{
			"nsg_id": acctest.Representation{RepType: acctest.Optional, Create: `${oci_core_network_security_group.test_network_security_group1.id}`, Update: `${oci_core_network_security_group.test_network_security_group1.id}`},
		},
	)
	OpensearchOpensearchClusterOmittedNsgIdRepresentation = acctest.RepresentationCopyWithRemovedProperties(
		OpensearchOpensearchClusterNsgIdRepresentation,
		[]string{"nsg_id"},
	)
	OpensearchOpensearchClusterEmptyNsgIdRepresentation = acctest.GetUpdatedRepresentationCopy(
		"nsg_id",
		acctest.Representation{RepType: acctest.Optional, Create: ``, Update: ``},
		OpensearchOpensearchClusterNsgIdRepresentation,
	)
	OpensearchOpensearchClusterNsg1Representation = acctest.RepresentationCopyWithNewProperties(
		CoreNetworkSecurityGroupRepresentation,
		map[string]interface{}{
			"display_name": acctest.Representation{RepType: acctest.Optional, Create: `tfOpensearchNsgCreate`},
		},
	)
	OpensearchOpensearchClusterNsg2Representation = acctest.RepresentationCopyWithNewProperties(
		CoreNetworkSecurityGroupRepresentation,
		map[string]interface{}{
			"display_name": acctest.Representation{RepType: acctest.Optional, Create: `tfOpensearchNsgUpdate`},
		},
	)
	OpensearchOpensearchClusterNsgIdUpdatedRepresentation = acctest.GetUpdatedRepresentationCopy(
		"nsg_id",
		acctest.Representation{RepType: acctest.Optional, Create: `${oci_core_network_security_group.test_network_security_group1.id}`, Update: `${oci_core_network_security_group.test_network_security_group2.id}`},
		OpensearchOpensearchClusterNsgIdRepresentation,
	)

	// Use an OpenSearch-specific user name so live acceptance-test runs do not
	// collide with the shared identity test user. Keep replay runs deterministic.
	OpensearchIdentityUserRepresentation = acctest.GetUpdatedRepresentationCopy(
		"name",
		acctest.Representation{
			RepType: acctest.Required,
			Create: `opensearch-` + utils.RandomStringOrHttpReplayValue(
				8,
				utils.CharsetLowerCaseWithoutDigits,
				"testuser",
			) + `@example.com`,
		},
		IdentityUserRepresentation,
	)

	OpensearchOpensearchClusterLoadBalancerConfigRepresentationUpdateLBaaS = map[string]interface{}{
		"load_balancer_service_type":          acctest.Representation{RepType: acctest.Required, Update: `LOAD_BALANCER`},
		"load_balancer_min_bandwidth_in_mbps": acctest.Representation{RepType: acctest.Optional, Update: `50`},
		"load_balancer_max_bandwidth_in_mbps": acctest.Representation{RepType: acctest.Optional, Update: `600`},
	}

	OpensearchOpensearchClusterLoadBalancerConfigRepresentationUpdateNLB = map[string]interface{}{
		"load_balancer_service_type": acctest.Representation{RepType: acctest.Required, Update: `NETWORK_LOAD_BALANCER`},
	}

	OpensearchOpensearchClusterRepresentationCreateLBaaS = map[string]interface{}{
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_lbaas`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterRepresentationUpdateNLB = map[string]interface{}{
		"load_balancer_config":               acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterLoadBalancerConfigRepresentationUpdateNLB},
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_nlb`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterRepresentationUpdateLBaaS = map[string]interface{}{
		"load_balancer_config":               acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterLoadBalancerConfigRepresentationUpdateLBaaS},
		"maintenance_details":                acctest.RepresentationGroup{RepType: acctest.Optional, Group: OpensearchOpensearchClusterMaintenanceDetailsRepresentation},
		"compartment_id":                     acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"data_node_count":                    acctest.Representation{RepType: acctest.Required, Create: `1`},
		"data_node_host_memory_gb":           acctest.Representation{RepType: acctest.Required, Create: `20`},
		"data_node_host_ocpu_count":          acctest.Representation{RepType: acctest.Required, Create: `2`},
		"data_node_host_type":                acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"data_node_storage_gb":               acctest.Representation{RepType: acctest.Required, Create: `50`},
		"display_name":                       acctest.Representation{RepType: acctest.Required, Create: `tf_provider_cluster_lbaas`},
		"master_node_count":                  acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_memory_gb":         acctest.Representation{RepType: acctest.Required, Create: `20`},
		"master_node_host_ocpu_count":        acctest.Representation{RepType: acctest.Required, Create: `1`},
		"master_node_host_type":              acctest.Representation{RepType: acctest.Required, Create: `FLEX`},
		"opendashboard_node_count":           acctest.Representation{RepType: acctest.Required, Create: `1`},
		"opendashboard_node_host_memory_gb":  acctest.Representation{RepType: acctest.Required, Create: `10`},
		"opendashboard_node_host_ocpu_count": acctest.Representation{RepType: acctest.Required, Create: `2`},
		"software_version":                   acctest.Representation{RepType: acctest.Required, Create: `2.11.0`},
		"subnet_compartment_id":              acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"subnet_id":                          acctest.Representation{RepType: acctest.Required, Create: `${oci_core_subnet.test_subnet.id}`},
		"vcn_compartment_id":                 acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
		"vcn_id":                             acctest.Representation{RepType: acctest.Required, Create: `${oci_core_vcn.test_vcn.id}`},
		"security_mode":                      acctest.Representation{RepType: acctest.Optional, Create: `DISABLED`},
		"lifecycle":                          acctest.RepresentationGroup{RepType: acctest.Required, Group: ignoreOpenSearchSystemTagsChangesRep},
	}

	OpensearchOpensearchClusterResourceDependencies4 = acctest.GenerateResourceFromRepresentationMap("oci_core_subnet", "test_subnet", acctest.Required, acctest.Create, CoreSubnetRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_vcn", "test_vcn", acctest.Required, acctest.Create, CoreVcnRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_identity_user", "test_user", acctest.Required, acctest.Create, OpensearchIdentityUserRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster_inbound", acctest.Optional, acctest.Update, OpensearchOpensearchClusterRepresentationRemoveCCS)

	OpensearchOpensearchClusterResourceDependenciesForCCS = acctest.GenerateResourceFromRepresentationMap("oci_core_subnet", "test_subnet", acctest.Required, acctest.Create, CoreSubnetRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_vcn", "test_vcn", acctest.Required, acctest.Create, CoreVcnRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_identity_user", "test_user", acctest.Required, acctest.Create, OpensearchIdentityUserRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster_inbound", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster_outbound", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentation)

	OpensearchOpensearchClusterResourceDependenciesForByoc = acctest.GenerateResourceFromRepresentationMap("oci_core_subnet", "test_subnet", acctest.Required, acctest.Create, CoreSubnetRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_vcn", "test_vcn", acctest.Required, acctest.Create, CoreVcnRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_identity_user", "test_user", acctest.Required, acctest.Create, OpensearchIdentityUserRepresentation) +
		acctest.GenerateDataSourceFromRepresentationMap(
			"oci_certificates_management_certificates", "existing",
			acctest.Required, acctest.Create,
			map[string]interface{}{
				"compartment_id": acctest.Representation{RepType: acctest.Required, Create: `${var.compartment_id}`},
				"name":           acctest.Representation{RepType: acctest.Required, Create: `Tersi-Certificate-DND-1`},
			},
		)

	OpensearchOpensearchClusterResourceDependencies = acctest.GenerateResourceFromRepresentationMap("oci_core_subnet", "test_subnet", acctest.Required, acctest.Create, CoreSubnetRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_vcn", "test_vcn", acctest.Required, acctest.Create, CoreVcnRepresentation) +
		DefinedTagsDependencies +
		acctest.GenerateResourceFromRepresentationMap("oci_identity_user", "test_user", acctest.Required, acctest.Create, OpensearchIdentityUserRepresentation)

	OpensearchOpensearchClusterSecurityMasterUserAuthDetailsDependencies = acctest.GenerateResourceFromRepresentationMap("oci_core_subnet", "test_subnet", acctest.Required, acctest.Create, CoreSubnetRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_vcn", "test_vcn", acctest.Required, acctest.Create, CoreVcnRepresentation)

	// Provisions the NSGs required by the nsg_id lifecycle test.
	OpensearchOpensearchClusterResourceDependenciesNsgId = acctest.GenerateResourceFromRepresentationMap("oci_core_subnet", "test_subnet", acctest.Required, acctest.Create, CoreSubnetRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_vcn", "test_vcn", acctest.Required, acctest.Create, CoreVcnRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_network_security_group", "test_network_security_group1", acctest.Required, acctest.Create, OpensearchOpensearchClusterNsg1Representation) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_network_security_group", "test_network_security_group2", acctest.Required, acctest.Create, OpensearchOpensearchClusterNsg2Representation)

	OpensearchOpensearchClusterResourceDependencies2 = acctest.GenerateResourceFromRepresentationMap("oci_core_subnet", "test_subnet", acctest.Required, acctest.Create, CoreSubnetRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_vcn", "test_vcn", acctest.Required, acctest.Create, CoreVcnRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_identity_user", "test_user", acctest.Required, acctest.Create, OpensearchIdentityUserRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster_inbound", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentation)

	OpensearchOpensearchClusterResourceDependencies3 = acctest.GenerateResourceFromRepresentationMap("oci_core_subnet", "test_subnet", acctest.Required, acctest.Create, CoreSubnetRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_core_vcn", "test_vcn", acctest.Required, acctest.Create, CoreVcnRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_identity_user", "test_user", acctest.Required, acctest.Create, OpensearchIdentityUserRepresentation) +
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster_inbound", acctest.Optional, acctest.Update, OpensearchOpensearchClusterRepresentation3) +
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster_outbound", acctest.Optional, acctest.Update, OpensearchOpensearchClusterRepresentation4)
)

func TestOpensearchOpensearchClusterResource_CCS(t *testing.T) {
	httpreplay.SetScenario("TestOpensearchOpensearchClusterResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)
	resourceName := "oci_opensearch_opensearch_cluster.test_opensearch_cluster_outbound"
	resourceNameForSource := "oci_opensearch_opensearch_cluster.test_opensearch_cluster_inbound"

	var resId, resId2 string
	// Save TF content to Create resource with optional properties. This has to be exactly the same as the config part in the "create with optionals" step in the test.
	acctest.SaveConfigContent(config+compartmentIdVariableStr+OpensearchOpensearchClusterResourceDependenciesForCCS+
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster_outbound", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentation)+
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster_inbound", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentation), "opensearch", "opensearchCluster", t)

	acctest.ResourceTest(t, testAccCheckOpensearchOpensearchClusterDestroy, []resource.TestStep{
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependenciesForCCS,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(

				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},
		//verify configure Remote
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies2 +
				acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster_outbound", acctest.Optional, acctest.Update, OpensearchOpensearchClusterRepresentation2),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(

				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("Resource recreated when it was supposed to be updated.")
					}
					return err
				},
			),
		},
		//verify CCS update
		{

			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies3,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(

				resource.TestCheckResourceAttr(resourceNameForSource, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceNameForSource, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceNameForSource, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceNameForSource, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceNameForSource, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceNameForSource, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceNameForSource, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "id"),
				resource.TestCheckResourceAttr(resourceNameForSource, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceNameForSource, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceNameForSource, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceNameForSource, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceNameForSource, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceNameForSource, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceNameForSource, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceNameForSource, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "state"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "subnet_id"),
				resource.TestCheckResourceAttr(resourceNameForSource, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "time_created"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceNameForSource, "vcn_id"),

				func(s *terraform.State) (err error) {
					_, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies4,
		},
	})
}

func TestOpensearchOpensearchClusterResource_upgrade(t *testing.T) {
	httpreplay.SetScenario("TestOpensearchOpensearchClusterResource_upgrade")
	defer httpreplay.SaveScenario()
	config := acctest.ProviderTestConfig()
	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)
	resourceName := "oci_opensearch_opensearch_cluster.test_opensearch_cluster"
	var resId, resId2 string
	// Save TF content to Create resource with optional properties. This has to be exactly the same as the config part in the "create with optionals" step in the test.
	acctest.SaveConfigContent(config+compartmentIdVariableStr+OpensearchOpensearchClusterResourceDependencies+
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterUpgradeBeforeRepresentation), "opensearch", "opensearchCluster", t)
	acctest.ResourceTest(t, testAccCheckOpensearchOpensearchClusterDestroy, []resource.TestStep{
		// verify Create
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterUpgradeBeforeRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "1.2.4"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "0"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),
				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},
		// verify major version upgrade
		{
			Config: func() string {
				configStr := config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
					acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Update, OpensearchOpensearchClusterUpgradeAfterRepresentation)
				return configStr
			}(),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.15.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),
				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("Resource recreated when it was supposed to be updated.")
					}
					return err
				},
			),
		},
	})
}

// issue-routing-tag: opensearch/default
func TestOpensearchOpensearchClusterResource_securityAttributesUpdate_1(t *testing.T) {
	httpreplay.SetScenario("TestOpensearchOpensearchClusterResource_sa")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)
	resourceName := "oci_opensearch_opensearch_cluster.test_opensearch_cluster"

	var resId, resId2 string
	// Save TF content to Create resource with optional properties. This has to be exactly the same as the config part in the "create with optionals" step in the test.
	acctest.SaveConfigContent(config+compartmentIdVariableStr+OpensearchOpensearchClusterResourceDependencies+
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentationSAUpdate), "opensearch", "opensearchCluster", t)

	acctest.ResourceTest(t, testAccCheckOpensearchOpensearchClusterDestroy, []resource.TestStep{
		//verify Create
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentationSAUpdate),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "search_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "search_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "security_attributes.%", "2"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},
		//try update
		{
			Config: func() string {
				configStr := config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
					acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Update, OpensearchOpensearchClusterRepresentationSAUpdate)
				return configStr
			}(),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "search_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "search_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "security_attributes.%", "2"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("Resource recreated when it was supposed to be updated.")
					}
					return err
				},
			),
		},
	})
}

// issue-routing-tag: opensearch/default
func TestOpensearchOpensearchClusterResource_nsgIdUpdate(t *testing.T) {
	httpreplay.SetScenario("TestOpensearchOpensearchClusterResource_nsgIdUpdate")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)
	resourceName := "oci_opensearch_opensearch_cluster.test_opensearch_cluster"
	createNsgResourceName := "oci_core_network_security_group.test_network_security_group1"
	updatedNsgResourceName := "oci_core_network_security_group.test_network_security_group2"

	var resId string
	clusterConfig := func(representation map[string]interface{}, mode acctest.RepresentationMode) string {
		return config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependenciesNsgId +
			acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, mode, representation)
	}
	assertClusterIDUnchanged := func(s *terraform.State) error {
		id, err := acctest.FromInstanceState(s, resourceName, "id")
		if err != nil {
			return err
		}
		if resId != id {
			return fmt.Errorf("Resource recreated when it was supposed to be updated.")
		}
		return nil
	}
	acctest.SaveConfigContent(config+compartmentIdVariableStr+OpensearchOpensearchClusterResourceDependenciesNsgId+
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterNsgIdRepresentation), "opensearch", "opensearchCluster", t)

	acctest.ResourceTest(t, testAccCheckOpensearchOpensearchClusterDestroy, []resource.TestStep{
		// verify Create with nsg_id
		{
			Config: clusterConfig(OpensearchOpensearchClusterNsgIdRepresentation, acctest.Create),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrPair(resourceName, "nsg_id", createNsgResourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},
		// Verify through the full plan/apply/refresh lifecycle that omitting nsg_id
		// preserves the existing NSG without recreating the cluster.
		{
			Config: clusterConfig(OpensearchOpensearchClusterOmittedNsgIdRepresentation, acctest.Update),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrPair(resourceName, "nsg_id", createNsgResourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				assertClusterIDUnchanged,
			),
		},
		// Remove the NSG from the cluster with an explicit empty nsg_id.
		{
			Config: clusterConfig(OpensearchOpensearchClusterEmptyNsgIdRepresentation, acctest.Update),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "nsg_id", ""),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				assertClusterIDUnchanged,
			),
		},
		// Add the original NSG back to the existing cluster.
		{
			Config: clusterConfig(OpensearchOpensearchClusterNsgIdRepresentation, acctest.Update),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrPair(resourceName, "nsg_id", createNsgResourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				assertClusterIDUnchanged,
			),
		},
		// Replace the original NSG with a different NSG.
		{
			Config: clusterConfig(OpensearchOpensearchClusterNsgIdUpdatedRepresentation, acctest.Update),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrPair(resourceName, "nsg_id", updatedNsgResourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				assertClusterIDUnchanged,
			),
		},
		// Remove the replacement NSG from the cluster.
		{
			Config: clusterConfig(OpensearchOpensearchClusterEmptyNsgIdRepresentation, acctest.Update),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "nsg_id", ""),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				assertClusterIDUnchanged,
			),
		},
	})
}

// issue-routing-tag: opensearch/default

func TestOpensearchOpensearchClusterResource_custom_certificate(t *testing.T) {
	httpreplay.SetScenario("TestOpensearchOpensearchClusterResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)
	resourceName := "oci_opensearch_opensearch_cluster.test_opensearch_cluster"

	var resId, resId2 string
	// Save TF content to Create resource with optional properties. This has to be exactly the same as the config part in the "create with optionals" step in the test.
	acctest.SaveConfigContent(config+compartmentIdVariableStr+OpensearchOpensearchClusterResourceDependenciesForByoc+
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterCertificatesRepresentation), "opensearch", "opensearchCluster", t)

	acctest.ResourceTest(t, testAccCheckOpensearchOpensearchClusterDestroy, []resource.TestStep{
		// verify Create
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependenciesForByoc +
				acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterCertificatesRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "data_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "search_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "search_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},
		// verify updates to certificates parameters
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependenciesForByoc +
				acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Update, OpensearchOpensearchClusterCertificatesRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "certificate_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "certificate_config.0.cluster_certificate_mode", "OCI_CERTIFICATES_SERVICE"),
				resource.TestCheckResourceAttr(resourceName, "certificate_config.0.dashboard_certificate_mode", "OCI_CERTIFICATES_SERVICE"),
				resource.TestCheckResourceAttrSet(resourceName, "certificate_config.0.open_search_api_certificate_id"),
				resource.TestCheckResourceAttrSet(resourceName, "certificate_config.0.open_search_dashboard_certificate_id"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "search_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "search_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("updatable parameters error %w", err)
					}
					return err
				},
			),
		},
	})
}

// issue-routing-tag: opensearch/default
func TestOpensearchOpensearchClusterResource_basic(t *testing.T) {
	httpreplay.SetScenario("TestOpensearchOpensearchClusterResource_basic")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()

	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)
	resourceName := "oci_opensearch_opensearch_cluster.test_opensearch_cluster"
	datasourceName := "data.oci_opensearch_opensearch_clusters.test_opensearch_clusters"
	singularDatasourceName := "data.oci_opensearch_opensearch_cluster.test_opensearch_cluster"

	var resId, resId2, resId3 string
	// Save TF content to Create resource with optional properties. This has to be exactly the same as the config part in the "create with optionals" step in the test.
	acctest.SaveConfigContent(config+compartmentIdVariableStr+OpensearchOpensearchClusterResourceDependencies+
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentation), "opensearch", "opensearchCluster", t)

	acctest.ResourceTest(t, testAccCheckOpensearchOpensearchClusterDestroy, []resource.TestStep{
		// verify Create
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentation),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "data_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_shape", "VM.Standard.E3.Flex"),
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "search_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "search_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},

		// verify horizontal resize
		{

			Config: func() string {
				configStr := config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
					acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Update, OpensearchOpensearchClusterHorizontalResizeRepresentation)

				return configStr
			}(),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "search_node_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "search_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("Resource recreated when it was supposed to be updated.")
					}
					return err
				},
			),
		},

		{Config: func() string {
			return config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies + acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Update, OpensearchOpensearchClusterTagsAfterHorizontalResizeRepresentation)
		}(), Check: acctest.ComposeAggregateTestCheckFuncWrapper( // Tags are applied now (no resize in this step) resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "1"),
			// Counts remain at the post-resize values
			resource.TestCheckResourceAttr(resourceName, "coordinator_node_count", "1"),
			resource.TestCheckResourceAttr(resourceName, "data_node_count", "2"),
			resource.TestCheckResourceAttr(resourceName, "ml_node_count", "2"),
			resource.TestCheckResourceAttr(resourceName, "search_node_count", "2"),
			resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),

			// Ensure no recreation
			func(s *terraform.State) (err error) {
				resIdAfterTags, err := acctest.FromInstanceState(s, resourceName, "id")
				if resId2 != resIdAfterTags {
					return fmt.Errorf("Resource recreated when it was supposed to be updated.")
				}
				return err
			},
		)},

		// verify vertical resize
		{

			Config: func() string {
				configStr := config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
					acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Update, OpensearchOpensearchClusterVerticalResizeRepresentation)

				// Print the log message after completing the Config assignment
				fmt.Printf("vertical resize completed: %s\n", configStr)
				return configStr
			}(),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "data_node_host_shape", "VM.Standard.E4.Flex"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_shape", "VM.Standard.E4.Flex"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_shape", "VM.Standard.E4.Flex"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_shape", "VM.Standard.E4.Flex"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_shape", "VM.Standard.E4.Flex"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_shape", "VM.Standard.E4.Flex"),

				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_memory_gb", "40"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_ocpu_count", "4"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "search_node_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "search_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "search_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "ml_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "40"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "4"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttr(resourceName, "state", "ACTIVE"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId3, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId2 != resId3 {
						return fmt.Errorf("Resource recreated when it was supposed to be updated.")
					}
					return err
				},
			),
		},

		{Config: func() string {
			// Reuse the exact same config as the prior (vertical resize) step
			return config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies + acctest.GenerateResourceFromRepresentationMap(
				"oci_opensearch_opensearch_cluster", "test_opensearch_cluster",
				acctest.Optional, acctest.Update, OpensearchOpensearchClusterVerticalResizeRepresentation)
		}(), Check: acctest.ComposeAggregateTestCheckFuncWrapper(resource.TestCheckResourceAttr(resourceName, "state", "ACTIVE"))},

		// delete before next Create
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies,
		},
		// verify Create with optionals
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentationWithEnforcingSecurityMode),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "security_mode", "DISABLED"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					if isEnableExportCompartment, _ := strconv.ParseBool(utils.GetEnvSettingWithDefault("enable_export_compartment", "true")); isEnableExportCompartment {
						if errExport := resourcediscovery.TestExportCompartmentWithResourceName(&resId, &compartmentId, resourceName); errExport != nil {
							return errExport
						}
					}
					return err
				},
			),
		},
		// verify updates to updatable parameters
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Update, OpensearchOpensearchClusterRepresentationWithEnforcingSecurityMode),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "coordinator_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "1"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "security_master_user_name"),
				resource.TestCheckResourceAttr(resourceName, "security_master_user_password_hash", "securityMasterUserPasswordHash2"),
				resource.TestCheckResourceAttr(resourceName, "security_mode", "ENFORCING"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),

				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("updatable parameters error %w", err)
					}
					return err
				},
			),
		},
		// verify datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_opensearch_opensearch_clusters", "test_opensearch_clusters", acctest.Optional, acctest.Update, OpensearchOpensearchClusterDataSourceRepresentation) +
				compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Update, OpensearchOpensearchClusterRepresentationWithEnforcingSecurityMode),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(datasourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(datasourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttrSet(datasourceName, "id"),
				resource.TestCheckResourceAttr(datasourceName, "state", "ACTIVE"),

				resource.TestCheckResourceAttr(datasourceName, "opensearch_cluster_collection.#", "1"),
				resource.TestCheckResourceAttr(datasourceName, "opensearch_cluster_collection.0.items.#", "1"),
			),
		},
		// verify singular datasource
		{
			Config: config +
				acctest.GenerateDataSourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Required, acctest.Create, OpensearchOpensearchClusterSingularDataSourceRepresentation) +
				compartmentIdVariableStr + OpensearchOpensearchClusterResourceConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(singularDatasourceName, "opensearch_cluster_id"),
				resource.TestCheckResourceAttr(singularDatasourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(singularDatasourceName, "coordinator_node_count", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "coordinator_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(singularDatasourceName, "coordinator_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(singularDatasourceName, "coordinator_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(singularDatasourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(singularDatasourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(singularDatasourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(singularDatasourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(singularDatasourceName, "display_name", "tf_provider_cluster_updated"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "id"),
				resource.TestCheckResourceAttr(singularDatasourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(singularDatasourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(singularDatasourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(singularDatasourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(singularDatasourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "security_master_user_name"),
				resource.TestCheckResourceAttr(singularDatasourceName, "security_master_user_password_hash", "securityMasterUserPasswordHash2"),
				resource.TestCheckResourceAttr(singularDatasourceName, "security_mode", "ENFORCING"),
				resource.TestCheckResourceAttr(singularDatasourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "state"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "time_created"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "time_updated"),
				resource.TestCheckResourceAttrSet(singularDatasourceName, "total_storage_gb"),
			),
		},
		// verify resource import
		{
			Config:            config + OpensearchOpensearchClusterRequiredOnlyResource,
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateVerifyIgnore: []string{
				"security_master_user_auth_details",
			},
			ResourceName: resourceName,
		},
	})
}

// issue-routing-tag: opensearch/default
func TestOpensearchOpensearchClusterResource_securityMasterUserAuthDetails_plainPassword(t *testing.T) {
	httpreplay.SetScenario("TestOpensearchOpensearchClusterResource_securityMasterUserAuthDetails_plainPassword")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()
	compartmentID := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIDVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentID)
	resourceName := "oci_opensearch_opensearch_cluster.test_opensearch_cluster"

	createConfig := config + compartmentIDVariableStr +
		OpensearchOpensearchClusterSecurityMasterUserAuthDetailsDependencies +
		acctest.GenerateResourceFromRepresentationMap(
			"oci_opensearch_opensearch_cluster", "test_opensearch_cluster",
			acctest.Required, acctest.Create,
			OpensearchOpensearchClusterSecurityMasterUserAuthCreateRepresentation)

	acctest.SaveConfigContent(createConfig, "opensearch", "opensearchClusterSecurityMasterUserAuthDetailsPlainPassword", t)
	acctest.ResourceTest(t, testAccCheckOpensearchOpensearchClusterDestroy, []resource.TestStep{
		{
			Config: createConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "security_mode", "ENFORCING"),
				resource.TestCheckResourceAttr(resourceName, "security_master_user_auth_details.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "security_master_user_auth_details.0.user_details.0.password_details.0.source_type", "PLAIN_PASSWORD"),
				resource.TestCheckResourceAttr(resourceName, "security_master_user_auth_details.0.user_details.0.username", "testuser"),
			),
		},
	})
}

// issue-routing-tag: opensearch/default
func TestOpensearchOpensearchClusterResource_securityMasterUserAuthDetails(t *testing.T) {
	vaultSecretID := utils.GetEnvSettingWithBlankDefault("vault_secret_id_for_os_cluster")
	if vaultSecretID == "" {
		t.Skip("set vault_secret_id_for_os_cluster to run this test")
	}

	httpreplay.SetScenario("TestOpensearchOpensearchClusterResource_securityMasterUserAuthDetails")
	defer httpreplay.SaveScenario()

	config := acctest.ProviderTestConfig()
	compartmentID := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIDVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentID)
	vaultSecretIDVariableStr := fmt.Sprintf("variable \"vault_secret_id\" { default = \"%s\" }\n", vaultSecretID)
	resourceName := "oci_opensearch_opensearch_cluster.test_opensearch_cluster"

	createConfig := config + compartmentIDVariableStr + vaultSecretIDVariableStr +
		OpensearchOpensearchClusterSecurityMasterUserAuthDetailsDependencies +
		acctest.GenerateResourceFromRepresentationMap(
			"oci_opensearch_opensearch_cluster", "test_opensearch_cluster",
			acctest.Required, acctest.Create,
			OpensearchOpensearchClusterSecurityMasterUserAuthCreateRepresentation)
	updateConfig := config + compartmentIDVariableStr + vaultSecretIDVariableStr +
		OpensearchOpensearchClusterSecurityMasterUserAuthDetailsDependencies +
		acctest.GenerateResourceFromRepresentationMap(
			"oci_opensearch_opensearch_cluster", "test_opensearch_cluster",
			acctest.Required, acctest.Update,
			OpensearchOpensearchClusterSecurityMasterUserAuthUpdateRepresentation)

	var resID string
	acctest.SaveConfigContent(createConfig, "opensearch", "opensearchClusterSecurityMasterUserAuthDetails", t)
	acctest.ResourceTest(t, testAccCheckOpensearchOpensearchClusterDestroy, []resource.TestStep{
		{
			Config: createConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "security_mode", "ENFORCING"),
				resource.TestCheckResourceAttr(resourceName, "security_master_user_auth_details.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "security_master_user_auth_details.0.user_details.0.password_details.0.source_type", "PLAIN_PASSWORD"),
				resource.TestCheckResourceAttrSet(resourceName, "security_master_user_auth_details.0.user_details.0.password_details.0.plain_password"),
				resource.TestCheckResourceAttr(resourceName, "security_master_user_auth_details.0.user_details.0.username", "testuser"),
				func(s *terraform.State) (err error) {
					resID, err = acctest.FromInstanceState(s, resourceName, "id")
					if err != nil {
						return err
					}
					if enabled, _ := strconv.ParseBool(utils.GetEnvSettingWithDefault("enable_export_compartment", "true")); enabled {
						return resourcediscovery.TestExportCompartmentWithResourceName(&resID, &compartmentID, resourceName)
					}
					return nil
				},
			),
		},
		{
			Config: updateConfig,
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "security_mode", "ENFORCING"),
				resource.TestCheckResourceAttr(resourceName, "security_master_user_auth_details.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "security_master_user_auth_details.0.user_details.0.password_details.0.source_type", "OCI_VAULT_SECRET"),
				resource.TestCheckResourceAttrSet(resourceName, "security_master_user_auth_details.0.user_details.0.password_details.0.vault_secret_id"),
				resource.TestCheckResourceAttr(resourceName, "security_master_user_auth_details.0.user_details.0.username", "testuser"),
				func(s *terraform.State) error {
					resID2, err := acctest.FromInstanceState(s, resourceName, "id")
					if err != nil {
						return err
					}
					if resID != resID2 {
						return fmt.Errorf("resource recreated when it was supposed to be updated")
					}
					return nil
				},
			),
		},
	})
}

func testAccCheckOpensearchOpensearchClusterDestroy(s *terraform.State) error {
	noResourceFound := true
	client := acctest.TestAccProvider.Meta().(*tf_client.OracleClients).OpensearchClusterClient()
	for _, rs := range s.RootModule().Resources {
		if rs.Type == "oci_opensearch_opensearch_cluster" {
			noResourceFound = false
			request := oci_opensearch.GetOpensearchClusterRequest{}

			tmp := rs.Primary.ID
			request.OpensearchClusterId = &tmp

			request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(true, "opensearch")

			response, err := client.GetOpensearchCluster(context.Background(), request)

			if err == nil {
				deletedLifecycleStates := map[string]bool{
					string(oci_opensearch.OpensearchClusterLifecycleStateDeleted): true,
				}
				if _, ok := deletedLifecycleStates[string(response.LifecycleState)]; !ok {
					//resource lifecycle state is not in expected deleted lifecycle states.
					return fmt.Errorf("resource lifecycle state: %s is not in expected deleted lifecycle states", response.LifecycleState)
				}
				//resource lifecycle state is in expected deleted lifecycle states. continue with next one.
				continue
			}

			//Verify that exception is for '404 not found'.
			if failure, isServiceError := common.IsServiceError(err); !isServiceError || failure.GetHTTPStatusCode() != 404 {
				return err
			}
		}
	}
	if noResourceFound {
		return fmt.Errorf("at least one resource was expected from the state file, but could not be found")
	}

	return nil
}

func init() {
	if acctest.DependencyGraph == nil {
		acctest.InitDependencyGraph()
	}
	if !acctest.InSweeperExcludeList("OpensearchOpensearchCluster") {
		resource.AddTestSweepers("OpensearchOpensearchCluster", &resource.Sweeper{
			Name:         "OpensearchOpensearchCluster",
			Dependencies: acctest.DependencyGraph["opensearchCluster"],
			F:            sweepOpensearchOpensearchClusterResource,
		})
	}
}

func getListOpensearchClusterShapes() ([]string, error) {
	var shapes []string
	opensearchClusterClient := acctest.GetTestClients(&schema.ResourceData{}).OpensearchClusterClient()
	listOpensearchClusterShapesRequest := oci_opensearch.ListOpensearchClusterShapesRequest{}

	listOpensearchClustersResponse, err := opensearchClusterClient.ListOpensearchClusterShapes(context.Background(), listOpensearchClusterShapesRequest)

	if err != nil {
		return shapes, fmt.Errorf("Error getting OpensearchCluster list %s \n", err)
	}
	for _, shape := range listOpensearchClustersResponse.Shapes {
		shapes = append(shapes, shape)
	}
	return shapes, nil
}

func sweepOpensearchOpensearchClusterResource(compartment string) error {
	opensearchClusterClient := acctest.GetTestClients(&schema.ResourceData{}).OpensearchClusterClient()
	opensearchClusterIds, err := getOpensearchOpensearchClusterIds(compartment)
	if err != nil {
		return err
	}
	for _, opensearchClusterId := range opensearchClusterIds {
		if ok := acctest.SweeperDefaultResourceId[opensearchClusterId]; !ok {
			deleteOpensearchClusterRequest := oci_opensearch.DeleteOpensearchClusterRequest{}

			deleteOpensearchClusterRequest.OpensearchClusterId = &opensearchClusterId

			deleteOpensearchClusterRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(true, "opensearch")
			_, error := opensearchClusterClient.DeleteOpensearchCluster(context.Background(), deleteOpensearchClusterRequest)
			if error != nil {
				fmt.Printf("Error deleting OpensearchCluster %s %s, It is possible that the resource is already deleted. Please verify manually \n", opensearchClusterId, error)
				continue
			}
			acctest.WaitTillCondition(acctest.TestAccProvider, &opensearchClusterId, OpensearchOpensearchClusterSweepWaitCondition, time.Duration(3*time.Minute),
				OpensearchOpensearchClusterSweepResponseFetchOperation, "opensearch", true)
		}
	}
	return nil
}

func getOpensearchOpensearchClusterIds(compartment string) ([]string, error) {
	ids := acctest.GetResourceIdsToSweep(compartment, "OpensearchClusterId")
	if ids != nil {
		return ids, nil
	}
	var resourceIds []string
	compartmentId := compartment
	opensearchClusterClient := acctest.GetTestClients(&schema.ResourceData{}).OpensearchClusterClient()

	listOpensearchClustersRequest := oci_opensearch.ListOpensearchClustersRequest{}
	listOpensearchClustersRequest.CompartmentId = &compartmentId
	listOpensearchClustersRequest.LifecycleState = oci_opensearch.OpensearchClusterLifecycleStateActive
	listOpensearchClustersResponse, err := opensearchClusterClient.ListOpensearchClusters(context.Background(), listOpensearchClustersRequest)

	if err != nil {
		return resourceIds, fmt.Errorf("Error getting OpensearchCluster list for compartment id : %s , %s \n", compartmentId, err)
	}
	for _, opensearchCluster := range listOpensearchClustersResponse.Items {
		id := *opensearchCluster.Id
		resourceIds = append(resourceIds, id)
		acctest.AddResourceIdToSweeperResourceIdMap(compartmentId, "OpensearchClusterId", id)
	}
	return resourceIds, nil
}

func OpensearchOpensearchClusterSweepWaitCondition(response common.OCIOperationResponse) bool {
	// Only stop if the resource is available beyond 3 mins. As there could be an issue for the sweeper to delete the resource and manual intervention required.
	if opensearchClusterResponse, ok := response.Response.(oci_opensearch.GetOpensearchClusterResponse); ok {
		return opensearchClusterResponse.LifecycleState != oci_opensearch.OpensearchClusterLifecycleStateDeleted
	}
	return false
}

func OpensearchOpensearchClusterSweepResponseFetchOperation(client *tf_client.OracleClients, resourceId *string, retryPolicy *common.RetryPolicy) error {
	_, err := client.OpensearchClusterClient().GetOpensearchCluster(context.Background(), oci_opensearch.GetOpensearchClusterRequest{
		OpensearchClusterId: resourceId,
		RequestMetadata: common.RequestMetadata{
			RetryPolicy: retryPolicy,
		},
	})
	return err
}

func TestOpensearchOpensearchClusterResource_loadBalancerConfig(t *testing.T) {
	httpreplay.SetScenario("TestOpensearchOpensearchClusterResource_loadBalancerConfig")
	defer httpreplay.SaveScenario()
	config := acctest.ProviderTestConfig()
	compartmentId := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	compartmentIdVariableStr := fmt.Sprintf("variable \"compartment_id\" { default = \"%s\" }\n", compartmentId)
	resourceName := "oci_opensearch_opensearch_cluster.test_opensearch_cluster"
	var resId, resId2 string
	// Save TF content to Create resource with optional properties. This has to be exactly the same as the config part in the "create with optionals" step in the test.
	acctest.SaveConfigContent(config+compartmentIdVariableStr+OpensearchOpensearchClusterResourceDependencies+
		acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentationCreateLBaaS), "opensearch", "opensearchCluster", t)
	acctest.ResourceTest(t, testAccCheckOpensearchOpensearchClusterDestroy, []resource.TestStep{
		// verify Create cluster with lbaas lb
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Create, OpensearchOpensearchClusterRepresentationCreateLBaaS),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_lbaas"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "0"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),
				resource.TestCheckResourceAttr(resourceName, "load_balancer_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "load_balancer_config.0.load_balancer_service_type", "LOAD_BALANCER"),
				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},
		// verify lbaas bandwidth update
		{
			Config: func() string {
				configStr := config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
					acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Update, OpensearchOpensearchClusterRepresentationUpdateLBaaS)
				return configStr
			}(),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_lbaas"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "id"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),
				resource.TestCheckResourceAttr(resourceName, "load_balancer_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "load_balancer_config.0.load_balancer_service_type", "LOAD_BALANCER"),
				resource.TestCheckResourceAttr(resourceName, "load_balancer_config.0.load_balancer_min_bandwidth_in_mbps", "50"),
				resource.TestCheckResourceAttr(resourceName, "load_balancer_config.0.load_balancer_max_bandwidth_in_mbps", "600"),
				func(s *terraform.State) (err error) {
					resId2, err = acctest.FromInstanceState(s, resourceName, "id")
					if resId != resId2 {
						return fmt.Errorf("Resource recreated when it was supposed to be updated.")
					}
					return err
				},
			),
		},

		// verify lbaas to nlb update
		{
			Config: config + compartmentIdVariableStr + OpensearchOpensearchClusterResourceDependencies +
				acctest.GenerateResourceFromRepresentationMap("oci_opensearch_opensearch_cluster", "test_opensearch_cluster", acctest.Optional, acctest.Update, OpensearchOpensearchClusterRepresentationUpdateNLB),
			Check: acctest.ComposeAggregateTestCheckFuncWrapper(
				resource.TestCheckResourceAttr(resourceName, "compartment_id", compartmentId),
				resource.TestCheckResourceAttr(resourceName, "data_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttr(resourceName, "data_node_host_type", "FLEX"),
				resource.TestCheckResourceAttr(resourceName, "data_node_storage_gb", "50"),
				resource.TestCheckResourceAttr(resourceName, "display_name", "tf_provider_cluster_nlb"),
				resource.TestCheckResourceAttr(resourceName, "master_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_memory_gb", "20"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_ocpu_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "master_node_host_type", "FLEX"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_fqdn"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_count", "1"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_memory_gb", "10"),
				resource.TestCheckResourceAttr(resourceName, "opendashboard_node_host_ocpu_count", "2"),
				resource.TestCheckResourceAttrSet(resourceName, "opendashboard_private_ip"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_fqdn"),
				resource.TestCheckResourceAttrSet(resourceName, "opensearch_private_ip"),
				resource.TestCheckResourceAttr(resourceName, "software_version", "2.11.0"),
				resource.TestCheckResourceAttrSet(resourceName, "state"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "subnet_id"),
				resource.TestCheckResourceAttr(resourceName, "freeform_tags.%", "0"),
				resource.TestCheckResourceAttr(resourceName, "system_tags.%", "0"),
				resource.TestCheckResourceAttrSet(resourceName, "time_created"),
				resource.TestCheckResourceAttrSet(resourceName, "total_storage_gb"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_compartment_id"),
				resource.TestCheckResourceAttrSet(resourceName, "vcn_id"),
				resource.TestCheckResourceAttr(resourceName, "load_balancer_config.#", "1"),
				resource.TestCheckResourceAttr(resourceName, "load_balancer_config.0.load_balancer_service_type", "NETWORK_LOAD_BALANCER"),
				func(s *terraform.State) (err error) {
					resId, err = acctest.FromInstanceState(s, resourceName, "id")
					return err
				},
			),
		},
	})
}

// issue-routing-tag: opensearch/default
func TestOpensearchOpensearchClusterResource_customerLogging(t *testing.T) {
	httpreplay.SetScenario("TestOpensearchOpensearchClusterResource_customerLogging")
	defer httpreplay.SaveScenario()

	compartmentID := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	resourceName := "oci_opensearch_opensearch_cluster.test_customer_logging"
	retentionPath := "logging_config.0.open_search_logging_config.0.log_retention_days"
	config := func(retention int, displayName string, withDataSources bool) string {
		result := acctest.ProviderTestConfig() + fmt.Sprintf(`
variable "compartment_id" { default = %q }
resource "oci_core_vcn" "customer_logging" {
  compartment_id = var.compartment_id
  cidr_block = "10.152.0.0/16"
  display_name = "tersi-5252-customer-logging"
}
resource "oci_core_subnet" "customer_logging" {
  compartment_id = var.compartment_id
  vcn_id = oci_core_vcn.customer_logging.id
  cidr_block = "10.152.0.0/24"
  display_name = "tersi-5252-customer-logging"
}
resource "oci_opensearch_opensearch_cluster" "test_customer_logging" {
  compartment_id = var.compartment_id
  display_name = %q
  software_version = "2.11.0"
  security_mode = "DISABLED"
  data_node_count = 1
  data_node_host_type = "FLEX"
  data_node_host_ocpu_count = 2
  data_node_host_memory_gb = 20
  data_node_storage_gb = 50
  master_node_count = 1
  master_node_host_type = "FLEX"
  master_node_host_ocpu_count = 1
  master_node_host_memory_gb = 20
  opendashboard_node_count = 1
  opendashboard_node_host_ocpu_count = 2
  opendashboard_node_host_memory_gb = 10
  vcn_id = oci_core_vcn.customer_logging.id
  vcn_compartment_id = var.compartment_id
  subnet_id = oci_core_subnet.customer_logging.id
  subnet_compartment_id = var.compartment_id
  logging_config {
    open_search_logging_config {
      log_retention_days = %d
    }
  }
}
`, compartmentID, displayName, retention)
		if withDataSources {
			result += `
data "oci_opensearch_opensearch_cluster" "customer_logging" {
  opensearch_cluster_id = oci_opensearch_opensearch_cluster.test_customer_logging.id
}
data "oci_opensearch_opensearch_clusters" "customer_logging" {
  compartment_id = var.compartment_id
  id = oci_opensearch_opensearch_cluster.test_customer_logging.id
}
`
		}
		return result
	}

	acctest.ResourceTest(t, testAccCheckOpensearchOpensearchClusterDestroy, []resource.TestStep{
		{
			Config: config(10, "tersi-5252-customer-logging", false),
			Check:  resource.TestCheckResourceAttr(resourceName, retentionPath, "10"),
		},
		{
			Config: config(11, "tersi-5252-customer-logging", false),
			Check:  resource.TestCheckResourceAttr(resourceName, retentionPath, "11"),
		},
		{
			Config: config(11, "tersi-5252-customer-logging", true),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.oci_opensearch_opensearch_cluster.customer_logging", retentionPath, "11"),
				resource.TestCheckResourceAttr("data.oci_opensearch_opensearch_clusters.customer_logging", "opensearch_cluster_collection.0.items.0."+retentionPath, "11"),
			),
		},
		{
			// An ordinary update must preserve logging without issuing a second logging operation.
			Config: config(11, "tersi-5252-customer-logging-updated", true),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(resourceName, "display_name", "tersi-5252-customer-logging-updated"),
				resource.TestCheckResourceAttr(resourceName, retentionPath, "11"),
			),
		},
	})
}

// issue-routing-tag: opensearch/default
func TestOpensearchOpensearchClusterResource_customerLoggingResourceDiscovery(t *testing.T) {
	resourceID := utils.GetEnvSettingWithBlankDefault("customer_logging_discovery_cluster_id")
	if resourceID == "" {
		t.Skip("Set TF_VAR_customer_logging_discovery_cluster_id to verify discovery of an existing test resource")
	}
	compartmentID := utils.GetEnvSettingWithBlankDefault("compartment_ocid")
	if compartmentID == "" {
		t.Fatal("TF_VAR_compartment_ocid is required for resource discovery")
	}
	if err := resourcediscovery.TestExportCompartmentWithResourceName(&resourceID, &compartmentID, "oci_opensearch_opensearch_cluster.customer_logging"); err != nil {
		t.Fatal(err)
	}
}
