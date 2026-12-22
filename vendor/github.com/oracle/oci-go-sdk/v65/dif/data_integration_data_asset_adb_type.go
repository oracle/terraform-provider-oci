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

// DataIntegrationDataAssetAdbTypeEnum Enum with underlying type: string
type DataIntegrationDataAssetAdbTypeEnum string

// Set of constants representing the allowable values for DataIntegrationDataAssetAdbTypeEnum
const (
	DataIntegrationDataAssetAdbTypeAdw DataIntegrationDataAssetAdbTypeEnum = "ADW"
	DataIntegrationDataAssetAdbTypeAtp DataIntegrationDataAssetAdbTypeEnum = "ATP"
)

var mappingDataIntegrationDataAssetAdbTypeEnum = map[string]DataIntegrationDataAssetAdbTypeEnum{
	"ADW": DataIntegrationDataAssetAdbTypeAdw,
	"ATP": DataIntegrationDataAssetAdbTypeAtp,
}

var mappingDataIntegrationDataAssetAdbTypeEnumLowerCase = map[string]DataIntegrationDataAssetAdbTypeEnum{
	"adw": DataIntegrationDataAssetAdbTypeAdw,
	"atp": DataIntegrationDataAssetAdbTypeAtp,
}

// GetDataIntegrationDataAssetAdbTypeEnumValues Enumerates the set of values for DataIntegrationDataAssetAdbTypeEnum
func GetDataIntegrationDataAssetAdbTypeEnumValues() []DataIntegrationDataAssetAdbTypeEnum {
	values := make([]DataIntegrationDataAssetAdbTypeEnum, 0)
	for _, v := range mappingDataIntegrationDataAssetAdbTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetDataIntegrationDataAssetAdbTypeEnumStringValues Enumerates the set of values in String for DataIntegrationDataAssetAdbTypeEnum
func GetDataIntegrationDataAssetAdbTypeEnumStringValues() []string {
	return []string{
		"ADW",
		"ATP",
	}
}

// GetMappingDataIntegrationDataAssetAdbTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingDataIntegrationDataAssetAdbTypeEnum(val string) (DataIntegrationDataAssetAdbTypeEnum, bool) {
	enum, ok := mappingDataIntegrationDataAssetAdbTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
