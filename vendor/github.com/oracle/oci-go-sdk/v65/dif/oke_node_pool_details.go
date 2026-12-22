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

// OkeNodePoolDetails Details used to create an OKE node pool.
type OkeNodePoolDetails struct {

	// Flag to determine the nodePool Type
	IsVirtualNode *bool `mandatory:"true" json:"isVirtualNode"`

	// Name of the OKE node pool. Must not exceed 32 characters.
	NodePoolName *string `mandatory:"true" json:"nodePoolName"`

	// Number of worker nodes in the node pool.
	Size *int `mandatory:"true" json:"size"`

	// Placement configuration for worker nodes.
	PlacementConfigs []OkeNodePoolPlacementConfig `mandatory:"true" json:"placementConfigs"`

	// Kubernetes version for the OKE node pool.
	KubernetesVersion *string `mandatory:"false" json:"kubernetesVersion"`

	// Shape to use for worker nodes in the node pool.
	NodeShape *string `mandatory:"false" json:"nodeShape"`

	// Number of OCPUs for flexible node shapes.
	Ocpus *float64 `mandatory:"false" json:"ocpus"`

	// Memory in GBs for flexible node shapes.
	MemoryInGBs *float64 `mandatory:"false" json:"memoryInGBs"`

	// OCID of the image to use for node pool workers.
	ImageId *string `mandatory:"false" json:"imageId"`

	// Boot volume size in GBs for worker nodes.
	BootVolumeSizeInGBs *int64 `mandatory:"false" json:"bootVolumeSizeInGBs"`

	// NSG OCIDs to associate with worker nodes.
	NodeNsgIds []string `mandatory:"false" json:"nodeNsgIds"`

	// Shape of the pods for Virtual Node Pools
	PodShape *string `mandatory:"false" json:"podShape"`

	// Pod subnet OCIDs used when the cluster uses VCN-native pod networking.
	PodSubnetIds []string `mandatory:"false" json:"podSubnetIds"`

	// NSG OCIDs to associate with pods.
	PodNsgIds []string `mandatory:"false" json:"podNsgIds"`

	// Maximum number of pods allowed per worker node.
	MaxPodsPerNode *int `mandatory:"false" json:"maxPodsPerNode"`

	// Metadata to apply to worker nodes.
	NodeMetadata map[string]string `mandatory:"false" json:"nodeMetadata"`

	// Initial labels that will be added to the Kubernetes Virtual Node object when it registers
	InitialVirtualNodeLabels []InitialVirtualNodeLabels `mandatory:"false" json:"initialVirtualNodeLabels"`

	// Taints will be applied to the Virtual Nodes of this Virtual Node Pool for Kubernetes scheduling.
	Taints []Taints `mandatory:"false" json:"taints"`
}

func (m OkeNodePoolDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m OkeNodePoolDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
