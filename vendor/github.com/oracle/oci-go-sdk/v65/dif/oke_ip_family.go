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

// OkeIpFamilyEnum Enum with underlying type: string
type OkeIpFamilyEnum string

// Set of constants representing the allowable values for OkeIpFamilyEnum
const (
	OkeIpFamilyIPv4 OkeIpFamilyEnum = "IPv4"
	OkeIpFamilyIPv6 OkeIpFamilyEnum = "IPv6"
)

var mappingOkeIpFamilyEnum = map[string]OkeIpFamilyEnum{
	"IPv4": OkeIpFamilyIPv4,
	"IPv6": OkeIpFamilyIPv6,
}

var mappingOkeIpFamilyEnumLowerCase = map[string]OkeIpFamilyEnum{
	"ipv4": OkeIpFamilyIPv4,
	"ipv6": OkeIpFamilyIPv6,
}

// GetOkeIpFamilyEnumValues Enumerates the set of values for OkeIpFamilyEnum
func GetOkeIpFamilyEnumValues() []OkeIpFamilyEnum {
	values := make([]OkeIpFamilyEnum, 0)
	for _, v := range mappingOkeIpFamilyEnum {
		values = append(values, v)
	}
	return values
}

// GetOkeIpFamilyEnumStringValues Enumerates the set of values in String for OkeIpFamilyEnum
func GetOkeIpFamilyEnumStringValues() []string {
	return []string{
		"IPv4",
		"IPv6",
	}
}

// GetMappingOkeIpFamilyEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingOkeIpFamilyEnum(val string) (OkeIpFamilyEnum, bool) {
	enum, ok := mappingOkeIpFamilyEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
