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

// DataIntegrationImportConflictResolutionTypeEnum Enum with underlying type: string
type DataIntegrationImportConflictResolutionTypeEnum string

// Set of constants representing the allowable values for DataIntegrationImportConflictResolutionTypeEnum
const (
	DataIntegrationImportConflictResolutionTypeDuplicate DataIntegrationImportConflictResolutionTypeEnum = "DUPLICATE"
	DataIntegrationImportConflictResolutionTypeReplace   DataIntegrationImportConflictResolutionTypeEnum = "REPLACE"
	DataIntegrationImportConflictResolutionTypeRetain    DataIntegrationImportConflictResolutionTypeEnum = "RETAIN"
)

var mappingDataIntegrationImportConflictResolutionTypeEnum = map[string]DataIntegrationImportConflictResolutionTypeEnum{
	"DUPLICATE": DataIntegrationImportConflictResolutionTypeDuplicate,
	"REPLACE":   DataIntegrationImportConflictResolutionTypeReplace,
	"RETAIN":    DataIntegrationImportConflictResolutionTypeRetain,
}

var mappingDataIntegrationImportConflictResolutionTypeEnumLowerCase = map[string]DataIntegrationImportConflictResolutionTypeEnum{
	"duplicate": DataIntegrationImportConflictResolutionTypeDuplicate,
	"replace":   DataIntegrationImportConflictResolutionTypeReplace,
	"retain":    DataIntegrationImportConflictResolutionTypeRetain,
}

// GetDataIntegrationImportConflictResolutionTypeEnumValues Enumerates the set of values for DataIntegrationImportConflictResolutionTypeEnum
func GetDataIntegrationImportConflictResolutionTypeEnumValues() []DataIntegrationImportConflictResolutionTypeEnum {
	values := make([]DataIntegrationImportConflictResolutionTypeEnum, 0)
	for _, v := range mappingDataIntegrationImportConflictResolutionTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetDataIntegrationImportConflictResolutionTypeEnumStringValues Enumerates the set of values in String for DataIntegrationImportConflictResolutionTypeEnum
func GetDataIntegrationImportConflictResolutionTypeEnumStringValues() []string {
	return []string{
		"DUPLICATE",
		"REPLACE",
		"RETAIN",
	}
}

// GetMappingDataIntegrationImportConflictResolutionTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingDataIntegrationImportConflictResolutionTypeEnum(val string) (DataIntegrationImportConflictResolutionTypeEnum, bool) {
	enum, ok := mappingDataIntegrationImportConflictResolutionTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
