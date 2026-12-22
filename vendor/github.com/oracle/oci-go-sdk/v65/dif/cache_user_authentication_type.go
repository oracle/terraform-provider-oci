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

// CacheUserAuthenticationTypeEnum Enum with underlying type: string
type CacheUserAuthenticationTypeEnum string

// Set of constants representing the allowable values for CacheUserAuthenticationTypeEnum
const (
	CacheUserAuthenticationTypePassword CacheUserAuthenticationTypeEnum = "PASSWORD"
	CacheUserAuthenticationTypeIam      CacheUserAuthenticationTypeEnum = "IAM"
)

var mappingCacheUserAuthenticationTypeEnum = map[string]CacheUserAuthenticationTypeEnum{
	"PASSWORD": CacheUserAuthenticationTypePassword,
	"IAM":      CacheUserAuthenticationTypeIam,
}

var mappingCacheUserAuthenticationTypeEnumLowerCase = map[string]CacheUserAuthenticationTypeEnum{
	"password": CacheUserAuthenticationTypePassword,
	"iam":      CacheUserAuthenticationTypeIam,
}

// GetCacheUserAuthenticationTypeEnumValues Enumerates the set of values for CacheUserAuthenticationTypeEnum
func GetCacheUserAuthenticationTypeEnumValues() []CacheUserAuthenticationTypeEnum {
	values := make([]CacheUserAuthenticationTypeEnum, 0)
	for _, v := range mappingCacheUserAuthenticationTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetCacheUserAuthenticationTypeEnumStringValues Enumerates the set of values in String for CacheUserAuthenticationTypeEnum
func GetCacheUserAuthenticationTypeEnumStringValues() []string {
	return []string{
		"PASSWORD",
		"IAM",
	}
}

// GetMappingCacheUserAuthenticationTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingCacheUserAuthenticationTypeEnum(val string) (CacheUserAuthenticationTypeEnum, bool) {
	enum, ok := mappingCacheUserAuthenticationTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
