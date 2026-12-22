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

// EnterpriseAiPrivateEndpointUpdateDetail Private endpoint settings to update for the hosted application. For an existing private endpoint, subnetId and resourceType are immutable. If a private endpoint is created through update, create defaults are applied before execution.
type EnterpriseAiPrivateEndpointUpdateDetail struct {

	// OCID of the customer's subnet where the private endpoint VNIC will reside.
	SubnetId *string `mandatory:"false" json:"subnetId"`

	// DNS Prefix of the private endpoint FQDN.
	DnsPrefix *string `mandatory:"false" json:"dnsPrefix"`

	// Flag that allows access to on-demand models using this private endpoint.
	IsAllowOnDemand *bool `mandatory:"false" json:"isAllowOnDemand"`

	// The resource type that Generative AI private endpoint can be used for.
	ResourceType ResourceTypeEnum `mandatory:"false" json:"resourceType,omitempty"`

	// A list of the OCIDs of the network security groups (NSGs) to add the private endpoint's VNIC to.
	NsgIds []string `mandatory:"false" json:"nsgIds"`
}

func (m EnterpriseAiPrivateEndpointUpdateDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m EnterpriseAiPrivateEndpointUpdateDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingResourceTypeEnum(string(m.ResourceType)); !ok && m.ResourceType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for ResourceType: %s. Supported values are: %s.", m.ResourceType, strings.Join(GetResourceTypeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
