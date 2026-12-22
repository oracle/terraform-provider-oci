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

// CacheClusterModeEnum Enum with underlying type: string
type CacheClusterModeEnum string

// Set of constants representing the allowable values for CacheClusterModeEnum
const (
	CacheClusterModeSharded    CacheClusterModeEnum = "SHARDED"
	CacheClusterModeNonsharded CacheClusterModeEnum = "NONSHARDED"
)

var mappingCacheClusterModeEnum = map[string]CacheClusterModeEnum{
	"SHARDED":    CacheClusterModeSharded,
	"NONSHARDED": CacheClusterModeNonsharded,
}

var mappingCacheClusterModeEnumLowerCase = map[string]CacheClusterModeEnum{
	"sharded":    CacheClusterModeSharded,
	"nonsharded": CacheClusterModeNonsharded,
}

// GetCacheClusterModeEnumValues Enumerates the set of values for CacheClusterModeEnum
func GetCacheClusterModeEnumValues() []CacheClusterModeEnum {
	values := make([]CacheClusterModeEnum, 0)
	for _, v := range mappingCacheClusterModeEnum {
		values = append(values, v)
	}
	return values
}

// GetCacheClusterModeEnumStringValues Enumerates the set of values in String for CacheClusterModeEnum
func GetCacheClusterModeEnumStringValues() []string {
	return []string{
		"SHARDED",
		"NONSHARDED",
	}
}

// GetMappingCacheClusterModeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCacheClusterModeEnum(val string) (CacheClusterModeEnum, bool) {
	enum, ok := mappingCacheClusterModeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
