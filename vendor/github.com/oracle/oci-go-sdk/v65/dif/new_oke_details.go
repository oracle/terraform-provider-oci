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

// NewOkeDetails Details used to create a new Oracle Kubernetes Engine cluster. When this object is provided, clusterId must not be provided.
type NewOkeDetails struct {

	// OCID of the VCN used for the OKE cluster endpoint, load balancer subnets, worker subnets, and pod subnets.
	VcnId *string `mandatory:"true" json:"vcnId"`

	// Kubernetes version for the OKE cluster.
	KubernetesVersion *string `mandatory:"true" json:"kubernetesVersion"`

	// OKE cluster type. If omitted, OKE service defaults may apply.
	Type OkeClusterTypeEnum `mandatory:"false" json:"type,omitempty"`

	// OCID of the subnet used for the Kubernetes API endpoint. Required when type is ENHANCED_CLUSTER.
	EndpointSubnetId *string `mandatory:"false" json:"endpointSubnetId"`

	// Whether a public IP should be enabled for the Kubernetes API endpoint.
	IsEndpointPublicIpEnabled *bool `mandatory:"false" json:"isEndpointPublicIpEnabled"`

	// NSG OCIDs to associate with the Kubernetes API endpoint.
	EndpointNsgIds []string `mandatory:"false" json:"endpointNsgIds"`

	// CNI type for the OKE cluster.
	CniType OkeCniTypeEnum `mandatory:"false" json:"cniType,omitempty"`

	// Subnet OCIDs used for Kubernetes service load balancers.
	ServiceLbSubnetIds []string `mandatory:"false" json:"serviceLbSubnetIds"`

	// IP families for the OKE cluster.
	IpFamilies []OkeIpFamilyEnum `mandatory:"false" json:"ipFamilies,omitempty"`

	// CIDR block used for pod IP addresses when applicable.
	PodsCidr *string `mandatory:"false" json:"podsCidr"`

	// CIDR block used for Kubernetes service IP addresses.
	ServicesCidr *string `mandatory:"false" json:"servicesCidr"`

	// Node pools to create for the OKE cluster.
	NodePools []OkeNodePoolDetails `mandatory:"false" json:"nodePools"`
}

func (m NewOkeDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m NewOkeDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingOkeClusterTypeEnum(string(m.Type)); !ok && m.Type != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Type: %s. Supported values are: %s.", m.Type, strings.Join(GetOkeClusterTypeEnumStringValues(), ",")))
	}
	if _, ok := GetMappingOkeCniTypeEnum(string(m.CniType)); !ok && m.CniType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for CniType: %s. Supported values are: %s.", m.CniType, strings.Join(GetOkeCniTypeEnumStringValues(), ",")))
	}
	for _, val := range m.IpFamilies {
		if _, ok := GetMappingOkeIpFamilyEnum(string(val)); !ok && val != "" {
			errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for IpFamilies: %s. Supported values are: %s.", val, strings.Join(GetOkeIpFamilyEnumStringValues(), ",")))
		}
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
