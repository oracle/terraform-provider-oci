// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Load Balancing API
//
// API for the Load Balancing service. Use this API to manage load balancers, backend sets, and related items. For more
// information, see Overview of Load Balancing (https://docs.oracle.com/iaas/Content/Balance/Concepts/balanceoverview.htm).
//

package loadbalancer

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// IcmpConfig The ICMP ping response configuration for a load balancer.
type IcmpConfig struct {

	// The source used to determine whether the load balancer responds to ICMP echo (ping)
	// requests.
	// * `VIP` - VIP refers to the load balancer's IP address. No ICMP backend set is
	//   configured, so the load balancer uses the VIP's default reachability behavior.
	// * `BACKEND_SET` - The backend set in `icmpBackendSetNames` controls whether the load
	//   balancer responds to ICMP echo requests.
	IcmpResponseBasedOn IcmpConfigIcmpResponseBasedOnEnum `mandatory:"true" json:"icmpResponseBasedOn"`

	// The list of backend set names that control whether the load balancer responds to ICMP
	// echo (ping) requests. Ping requests are commonly used to verify that a network endpoint
	// is reachable.
	// Each backend set specified in this field controls whether the load balancer responds to
	// ping requests.
	// This field is present only when `icmpResponseBasedOn` is `BACKEND_SET`. When
	// `icmpResponseBasedOn` is `VIP`, this field is omitted.
	// Example: `["example_backend_set"]`
	IcmpBackendSetNames []string `mandatory:"false" json:"icmpBackendSetNames"`
}

func (m IcmpConfig) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m IcmpConfig) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingIcmpConfigIcmpResponseBasedOnEnum(string(m.IcmpResponseBasedOn)); !ok && m.IcmpResponseBasedOn != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for IcmpResponseBasedOn: %s. Supported values are: %s.", m.IcmpResponseBasedOn, strings.Join(GetIcmpConfigIcmpResponseBasedOnEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// IcmpConfigIcmpResponseBasedOnEnum Enum with underlying type: string
type IcmpConfigIcmpResponseBasedOnEnum string

// Set of constants representing the allowable values for IcmpConfigIcmpResponseBasedOnEnum
const (
	IcmpConfigIcmpResponseBasedOnVip        IcmpConfigIcmpResponseBasedOnEnum = "VIP"
	IcmpConfigIcmpResponseBasedOnBackendSet IcmpConfigIcmpResponseBasedOnEnum = "BACKEND_SET"
)

var mappingIcmpConfigIcmpResponseBasedOnEnum = map[string]IcmpConfigIcmpResponseBasedOnEnum{
	"VIP":         IcmpConfigIcmpResponseBasedOnVip,
	"BACKEND_SET": IcmpConfigIcmpResponseBasedOnBackendSet,
}

var mappingIcmpConfigIcmpResponseBasedOnEnumLowerCase = map[string]IcmpConfigIcmpResponseBasedOnEnum{
	"vip":         IcmpConfigIcmpResponseBasedOnVip,
	"backend_set": IcmpConfigIcmpResponseBasedOnBackendSet,
}

// GetIcmpConfigIcmpResponseBasedOnEnumValues Enumerates the set of values for IcmpConfigIcmpResponseBasedOnEnum
func GetIcmpConfigIcmpResponseBasedOnEnumValues() []IcmpConfigIcmpResponseBasedOnEnum {
	values := make([]IcmpConfigIcmpResponseBasedOnEnum, 0)
	for _, v := range mappingIcmpConfigIcmpResponseBasedOnEnum {
		values = append(values, v)
	}
	return values
}

// GetIcmpConfigIcmpResponseBasedOnEnumStringValues Enumerates the set of values in String for IcmpConfigIcmpResponseBasedOnEnum
func GetIcmpConfigIcmpResponseBasedOnEnumStringValues() []string {
	return []string{
		"VIP",
		"BACKEND_SET",
	}
}

// GetMappingIcmpConfigIcmpResponseBasedOnEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingIcmpConfigIcmpResponseBasedOnEnum(val string) (IcmpConfigIcmpResponseBasedOnEnum, bool) {
	enum, ok := mappingIcmpConfigIcmpResponseBasedOnEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
