// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// DataIntelligences Control Plane API
//
// Use the DataIntelligences Control Plane API to manage dataIntelligences.
//

package dif

import (
	"strings"
)

// NetworkModeEnum Enum with underlying type: string
type NetworkModeEnum string

// Set of constants representing the allowable values for NetworkModeEnum
const (
	NetworkModeCustom  NetworkModeEnum = "CUSTOM"
	NetworkModeManaged NetworkModeEnum = "MANAGED"
)

var mappingNetworkModeEnum = map[string]NetworkModeEnum{
	"CUSTOM":  NetworkModeCustom,
	"MANAGED": NetworkModeManaged,
}

var mappingNetworkModeEnumLowerCase = map[string]NetworkModeEnum{
	"custom":  NetworkModeCustom,
	"managed": NetworkModeManaged,
}

// GetNetworkModeEnumValues Enumerates the set of values for NetworkModeEnum
func GetNetworkModeEnumValues() []NetworkModeEnum {
	values := make([]NetworkModeEnum, 0)
	for _, v := range mappingNetworkModeEnum {
		values = append(values, v)
	}
	return values
}

// GetNetworkModeEnumStringValues Enumerates the set of values in String for NetworkModeEnum
func GetNetworkModeEnumStringValues() []string {
	return []string{
		"CUSTOM",
		"MANAGED",
	}
}

// GetMappingNetworkModeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingNetworkModeEnum(val string) (NetworkModeEnum, bool) {
	enum, ok := mappingNetworkModeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
