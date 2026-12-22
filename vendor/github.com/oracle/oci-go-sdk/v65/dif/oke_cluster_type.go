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

// OkeClusterTypeEnum Enum with underlying type: string
type OkeClusterTypeEnum string

// Set of constants representing the allowable values for OkeClusterTypeEnum
const (
	OkeClusterTypeBasicCluster    OkeClusterTypeEnum = "BASIC_CLUSTER"
	OkeClusterTypeEnhancedCluster OkeClusterTypeEnum = "ENHANCED_CLUSTER"
)

var mappingOkeClusterTypeEnum = map[string]OkeClusterTypeEnum{
	"BASIC_CLUSTER":    OkeClusterTypeBasicCluster,
	"ENHANCED_CLUSTER": OkeClusterTypeEnhancedCluster,
}

var mappingOkeClusterTypeEnumLowerCase = map[string]OkeClusterTypeEnum{
	"basic_cluster":    OkeClusterTypeBasicCluster,
	"enhanced_cluster": OkeClusterTypeEnhancedCluster,
}

// GetOkeClusterTypeEnumValues Enumerates the set of values for OkeClusterTypeEnum
func GetOkeClusterTypeEnumValues() []OkeClusterTypeEnum {
	values := make([]OkeClusterTypeEnum, 0)
	for _, v := range mappingOkeClusterTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetOkeClusterTypeEnumStringValues Enumerates the set of values in String for OkeClusterTypeEnum
func GetOkeClusterTypeEnumStringValues() []string {
	return []string{
		"BASIC_CLUSTER",
		"ENHANCED_CLUSTER",
	}
}

// GetMappingOkeClusterTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingOkeClusterTypeEnum(val string) (OkeClusterTypeEnum, bool) {
	enum, ok := mappingOkeClusterTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
