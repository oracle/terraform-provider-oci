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

// CacheUserStatusEnum Enum with underlying type: string
type CacheUserStatusEnum string

// Set of constants representing the allowable values for CacheUserStatusEnum
const (
	CacheUserStatusOn  CacheUserStatusEnum = "ON"
	CacheUserStatusOff CacheUserStatusEnum = "OFF"
)

var mappingCacheUserStatusEnum = map[string]CacheUserStatusEnum{
	"ON":  CacheUserStatusOn,
	"OFF": CacheUserStatusOff,
}

var mappingCacheUserStatusEnumLowerCase = map[string]CacheUserStatusEnum{
	"on":  CacheUserStatusOn,
	"off": CacheUserStatusOff,
}

// GetCacheUserStatusEnumValues Enumerates the set of values for CacheUserStatusEnum
func GetCacheUserStatusEnumValues() []CacheUserStatusEnum {
	values := make([]CacheUserStatusEnum, 0)
	for _, v := range mappingCacheUserStatusEnum {
		values = append(values, v)
	}
	return values
}

// GetCacheUserStatusEnumStringValues Enumerates the set of values in String for CacheUserStatusEnum
func GetCacheUserStatusEnumStringValues() []string {
	return []string{
		"ON",
		"OFF",
	}
}

// GetMappingCacheUserStatusEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCacheUserStatusEnum(val string) (CacheUserStatusEnum, bool) {
	enum, ok := mappingCacheUserStatusEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
