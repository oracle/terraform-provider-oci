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

// OkeArtifactActionEnum Enum with underlying type: string
type OkeArtifactActionEnum string

// Set of constants representing the allowable values for OkeArtifactActionEnum
const (
	OkeArtifactActionCreate OkeArtifactActionEnum = "CREATE"
	OkeArtifactActionDelete OkeArtifactActionEnum = "DELETE"
)

var mappingOkeArtifactActionEnum = map[string]OkeArtifactActionEnum{
	"CREATE": OkeArtifactActionCreate,
	"DELETE": OkeArtifactActionDelete,
}

var mappingOkeArtifactActionEnumLowerCase = map[string]OkeArtifactActionEnum{
	"create": OkeArtifactActionCreate,
	"delete": OkeArtifactActionDelete,
}

// GetOkeArtifactActionEnumValues Enumerates the set of values for OkeArtifactActionEnum
func GetOkeArtifactActionEnumValues() []OkeArtifactActionEnum {
	values := make([]OkeArtifactActionEnum, 0)
	for _, v := range mappingOkeArtifactActionEnum {
		values = append(values, v)
	}
	return values
}

// GetOkeArtifactActionEnumStringValues Enumerates the set of values in String for OkeArtifactActionEnum
func GetOkeArtifactActionEnumStringValues() []string {
	return []string{
		"CREATE",
		"DELETE",
	}
}

// GetMappingOkeArtifactActionEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingOkeArtifactActionEnum(val string) (OkeArtifactActionEnum, bool) {
	enum, ok := mappingOkeArtifactActionEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
