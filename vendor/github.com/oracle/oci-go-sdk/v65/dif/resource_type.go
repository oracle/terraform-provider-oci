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

// ResourceTypeEnum Enum with underlying type: string
type ResourceTypeEnum string

// Set of constants representing the allowable values for ResourceTypeEnum
const (
	ResourceTypeApplication ResourceTypeEnum = "APPLICATION"
	ResourceTypeEndpoint    ResourceTypeEnum = "ENDPOINT"
)

var mappingResourceTypeEnum = map[string]ResourceTypeEnum{
	"APPLICATION": ResourceTypeApplication,
	"ENDPOINT":    ResourceTypeEndpoint,
}

var mappingResourceTypeEnumLowerCase = map[string]ResourceTypeEnum{
	"application": ResourceTypeApplication,
	"endpoint":    ResourceTypeEndpoint,
}

// GetResourceTypeEnumValues Enumerates the set of values for ResourceTypeEnum
func GetResourceTypeEnumValues() []ResourceTypeEnum {
	values := make([]ResourceTypeEnum, 0)
	for _, v := range mappingResourceTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetResourceTypeEnumStringValues Enumerates the set of values in String for ResourceTypeEnum
func GetResourceTypeEnumStringValues() []string {
	return []string{
		"APPLICATION",
		"ENDPOINT",
	}
}

// GetMappingResourceTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingResourceTypeEnum(val string) (ResourceTypeEnum, bool) {
	enum, ok := mappingResourceTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
