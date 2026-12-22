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

// AidpDbConnectionProfileEnum Enum with underlying type: string
type AidpDbConnectionProfileEnum string

// Set of constants representing the allowable values for AidpDbConnectionProfileEnum
const (
	AidpDbConnectionProfileHigh     AidpDbConnectionProfileEnum = "HIGH"
	AidpDbConnectionProfileMedium   AidpDbConnectionProfileEnum = "MEDIUM"
	AidpDbConnectionProfileLow      AidpDbConnectionProfileEnum = "LOW"
	AidpDbConnectionProfileTp       AidpDbConnectionProfileEnum = "TP"
	AidpDbConnectionProfileTpurgent AidpDbConnectionProfileEnum = "TPURGENT"
)

var mappingAidpDbConnectionProfileEnum = map[string]AidpDbConnectionProfileEnum{
	"HIGH":     AidpDbConnectionProfileHigh,
	"MEDIUM":   AidpDbConnectionProfileMedium,
	"LOW":      AidpDbConnectionProfileLow,
	"TP":       AidpDbConnectionProfileTp,
	"TPURGENT": AidpDbConnectionProfileTpurgent,
}

var mappingAidpDbConnectionProfileEnumLowerCase = map[string]AidpDbConnectionProfileEnum{
	"high":     AidpDbConnectionProfileHigh,
	"medium":   AidpDbConnectionProfileMedium,
	"low":      AidpDbConnectionProfileLow,
	"tp":       AidpDbConnectionProfileTp,
	"tpurgent": AidpDbConnectionProfileTpurgent,
}

// GetAidpDbConnectionProfileEnumValues Enumerates the set of values for AidpDbConnectionProfileEnum
func GetAidpDbConnectionProfileEnumValues() []AidpDbConnectionProfileEnum {
	values := make([]AidpDbConnectionProfileEnum, 0)
	for _, v := range mappingAidpDbConnectionProfileEnum {
		values = append(values, v)
	}
	return values
}

// GetAidpDbConnectionProfileEnumStringValues Enumerates the set of values in String for AidpDbConnectionProfileEnum
func GetAidpDbConnectionProfileEnumStringValues() []string {
	return []string{
		"HIGH",
		"MEDIUM",
		"LOW",
		"TP",
		"TPURGENT",
	}
}

// GetMappingAidpDbConnectionProfileEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingAidpDbConnectionProfileEnum(val string) (AidpDbConnectionProfileEnum, bool) {
	enum, ok := mappingAidpDbConnectionProfileEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
