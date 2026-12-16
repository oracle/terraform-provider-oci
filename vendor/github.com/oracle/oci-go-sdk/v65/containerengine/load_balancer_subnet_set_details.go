// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Kubernetes Engine API
//
// API for the Kubernetes Engine service (also known as the Container Engine for Kubernetes service). Use this API to build, deploy,
// and manage cloud-native applications. For more information, see
// Overview of Kubernetes Engine (https://docs.oracle.com/iaas/Content/ContEng/Concepts/contengoverview.htm).
//

package containerengine

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// LoadBalancerSubnetSetDetails A visibility-specific ordered subnet selection for Kubernetes Service load balancers.
type LoadBalancerSubnetSetDetails struct {

	// The frontend visibility for Services that use this subnet selection.
	Visibility LoadBalancerSubnetSetDetailsVisibilityEnum `mandatory:"true" json:"visibility"`

	// The OCIDs of the selected subnets in order. Provide one regional subnet
	// or two AD-local subnets. Network Load Balancers use the first subnet.
	SubnetIds []string `mandatory:"true" json:"subnetIds"`
}

func (m LoadBalancerSubnetSetDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m LoadBalancerSubnetSetDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingLoadBalancerSubnetSetDetailsVisibilityEnum(string(m.Visibility)); !ok && m.Visibility != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Visibility: %s. Supported values are: %s.", m.Visibility, strings.Join(GetLoadBalancerSubnetSetDetailsVisibilityEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// LoadBalancerSubnetSetDetailsVisibilityEnum Enum with underlying type: string
type LoadBalancerSubnetSetDetailsVisibilityEnum string

// Set of constants representing the allowable values for LoadBalancerSubnetSetDetailsVisibilityEnum
const (
	LoadBalancerSubnetSetDetailsVisibilityPublic  LoadBalancerSubnetSetDetailsVisibilityEnum = "PUBLIC"
	LoadBalancerSubnetSetDetailsVisibilityPrivate LoadBalancerSubnetSetDetailsVisibilityEnum = "PRIVATE"
)

var mappingLoadBalancerSubnetSetDetailsVisibilityEnum = map[string]LoadBalancerSubnetSetDetailsVisibilityEnum{
	"PUBLIC":  LoadBalancerSubnetSetDetailsVisibilityPublic,
	"PRIVATE": LoadBalancerSubnetSetDetailsVisibilityPrivate,
}

var mappingLoadBalancerSubnetSetDetailsVisibilityEnumLowerCase = map[string]LoadBalancerSubnetSetDetailsVisibilityEnum{
	"public":  LoadBalancerSubnetSetDetailsVisibilityPublic,
	"private": LoadBalancerSubnetSetDetailsVisibilityPrivate,
}

// GetLoadBalancerSubnetSetDetailsVisibilityEnumValues Enumerates the set of values for LoadBalancerSubnetSetDetailsVisibilityEnum
func GetLoadBalancerSubnetSetDetailsVisibilityEnumValues() []LoadBalancerSubnetSetDetailsVisibilityEnum {
	values := make([]LoadBalancerSubnetSetDetailsVisibilityEnum, 0)
	for _, v := range mappingLoadBalancerSubnetSetDetailsVisibilityEnum {
		values = append(values, v)
	}
	return values
}

// GetLoadBalancerSubnetSetDetailsVisibilityEnumStringValues Enumerates the set of values in String for LoadBalancerSubnetSetDetailsVisibilityEnum
func GetLoadBalancerSubnetSetDetailsVisibilityEnumStringValues() []string {
	return []string{
		"PUBLIC",
		"PRIVATE",
	}
}

// GetMappingLoadBalancerSubnetSetDetailsVisibilityEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingLoadBalancerSubnetSetDetailsVisibilityEnum(val string) (LoadBalancerSubnetSetDetailsVisibilityEnum, bool) {
	enum, ok := mappingLoadBalancerSubnetSetDetailsVisibilityEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
