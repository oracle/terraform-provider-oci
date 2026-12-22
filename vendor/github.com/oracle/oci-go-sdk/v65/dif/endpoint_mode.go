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

// EndpointModeEnum Enum with underlying type: string
type EndpointModeEnum string

// Set of constants representing the allowable values for EndpointModeEnum
const (
	EndpointModePublic  EndpointModeEnum = "PUBLIC"
	EndpointModePrivate EndpointModeEnum = "PRIVATE"
)

var mappingEndpointModeEnum = map[string]EndpointModeEnum{
	"PUBLIC":  EndpointModePublic,
	"PRIVATE": EndpointModePrivate,
}

var mappingEndpointModeEnumLowerCase = map[string]EndpointModeEnum{
	"public":  EndpointModePublic,
	"private": EndpointModePrivate,
}

// GetEndpointModeEnumValues Enumerates the set of values for EndpointModeEnum
func GetEndpointModeEnumValues() []EndpointModeEnum {
	values := make([]EndpointModeEnum, 0)
	for _, v := range mappingEndpointModeEnum {
		values = append(values, v)
	}
	return values
}

// GetEndpointModeEnumStringValues Enumerates the set of values in String for EndpointModeEnum
func GetEndpointModeEnumStringValues() []string {
	return []string{
		"PUBLIC",
		"PRIVATE",
	}
}

// GetMappingEndpointModeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingEndpointModeEnum(val string) (EndpointModeEnum, bool) {
	enum, ok := mappingEndpointModeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
