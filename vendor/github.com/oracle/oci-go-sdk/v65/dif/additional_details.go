// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// DataIntelligences Control Plane API
//
// Use the DataIntelligences Control Plane API to manage dataIntelligences.
//

package dif

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// AdditionalDetails Additional details about the provisioned services
type AdditionalDetails struct {

	// connections assigned to Golden Gate deployment
	AssignedConnections []AssignedConnectionDetails `mandatory:"false" json:"assignedConnections"`

	// OCID of model
	ModelId *string `mandatory:"false" json:"modelId"`

	// version of model
	ModelVersion *string `mandatory:"false" json:"modelVersion"`

	// region of cluster
	OciRegion *string `mandatory:"false" json:"ociRegion"`

	// details of all endpoints assigned to cluster
	EndpointDetails []EndpointAdditional `mandatory:"false" json:"endpointDetails"`

	// OCID of model
	PrivateEndpointId *string `mandatory:"false" json:"privateEndpointId"`

	// OCID of Enterprise AI private endpoint.
	EnterpriseAiPrivateEndpointId *string `mandatory:"false" json:"enterpriseAiPrivateEndpointId"`

	// Identifier of Enterprise AI vector store. Structured vector stores use OCIDs and unstructured vector stores use vs_* identifiers.
	VectorStoreId *string `mandatory:"false" json:"vectorStoreId"`

	// OCID of Enterprise AI project.
	ProjectId *string `mandatory:"false" json:"projectId"`

	// OCID of cluster assigned to OMK cluster-namespace.
	ClusterId *string `mandatory:"false" json:"clusterId"`

	// Kubernetes namespace-name of omk cluster-namespace.
	NamespaceName *string `mandatory:"false" json:"namespaceName"`

	// OKE node pools created for the cluster.
	NodePools []OkeNodePoolAdditionalDetails `mandatory:"false" json:"nodePools"`

	// Helm releases deployed to the OKE cluster.
	HelmReleases []HelmReleaseDetails `mandatory:"false" json:"helmReleases"`

	// OCID of Cluster Config for the Kafka Cluster
	KafkaClusterConfigId *string `mandatory:"false" json:"kafkaClusterConfigId"`

	// Owner of the lifecycle management.
	ManagedBy *string `mandatory:"false" json:"managedBy"`

	ConfigSet *CacheConfigSetAdditionalDetails `mandatory:"false" json:"configSet"`

	// OCI Cache Users attached to the Cache Cluster.
	UsersAttached []CacheUserAttachmentDetails `mandatory:"false" json:"usersAttached"`
}

func (m AdditionalDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m AdditionalDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
