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

// UpdateOkeDetails Details used to update an existing Oracle Kubernetes Engine cluster. Uses create payload field names, but only includes updateable fields.
type UpdateOkeDetails struct {

	// Kubernetes version for the OKE cluster.
	KubernetesVersion *string `mandatory:"false" json:"kubernetesVersion"`

	// Whether a public IP should be enabled for the Kubernetes API endpoint.
	IsEndpointPublicIpEnabled *bool `mandatory:"false" json:"isEndpointPublicIpEnabled"`

	// NSG OCIDs to associate with the Kubernetes API endpoint.
	EndpointNsgIds []string `mandatory:"false" json:"endpointNsgIds"`

	// Node pools to update for the OKE cluster.
	NodePools []OkeNodePoolUpdateDetails `mandatory:"false" json:"nodePools"`
}

func (m UpdateOkeDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m UpdateOkeDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
