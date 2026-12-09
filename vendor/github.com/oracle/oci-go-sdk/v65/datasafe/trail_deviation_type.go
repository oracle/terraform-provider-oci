// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Data Safe API
//
// APIs for using Oracle Data Safe.
//

package datasafe

import (
	"strings"
)

// TrailDeviationTypeEnum Enum with underlying type: string
type TrailDeviationTypeEnum string

// Set of constants representing the allowable values for TrailDeviationTypeEnum
const (
	TrailDeviationTypeRetentionWindowExceeded         TrailDeviationTypeEnum = "RETENTION_WINDOW_EXCEEDED"
	TrailDeviationTypeStartDateDeviation              TrailDeviationTypeEnum = "START_DATE_DEVIATION"
	TrailDeviationTypeStatusDeviation                 TrailDeviationTypeEnum = "STATUS_DEVIATION"
	TrailDeviationTypeAutoPurgeDeviation              TrailDeviationTypeEnum = "AUTO_PURGE_DEVIATION"
	TrailDeviationTypeUpdateLastArchivalTimeDeviation TrailDeviationTypeEnum = "UPDATE_LAST_ARCHIVAL_TIME_DEVIATION"
)

var mappingTrailDeviationTypeEnum = map[string]TrailDeviationTypeEnum{
	"RETENTION_WINDOW_EXCEEDED":           TrailDeviationTypeRetentionWindowExceeded,
	"START_DATE_DEVIATION":                TrailDeviationTypeStartDateDeviation,
	"STATUS_DEVIATION":                    TrailDeviationTypeStatusDeviation,
	"AUTO_PURGE_DEVIATION":                TrailDeviationTypeAutoPurgeDeviation,
	"UPDATE_LAST_ARCHIVAL_TIME_DEVIATION": TrailDeviationTypeUpdateLastArchivalTimeDeviation,
}

var mappingTrailDeviationTypeEnumLowerCase = map[string]TrailDeviationTypeEnum{
	"retention_window_exceeded":           TrailDeviationTypeRetentionWindowExceeded,
	"start_date_deviation":                TrailDeviationTypeStartDateDeviation,
	"status_deviation":                    TrailDeviationTypeStatusDeviation,
	"auto_purge_deviation":                TrailDeviationTypeAutoPurgeDeviation,
	"update_last_archival_time_deviation": TrailDeviationTypeUpdateLastArchivalTimeDeviation,
}

// GetTrailDeviationTypeEnumValues Enumerates the set of values for TrailDeviationTypeEnum
func GetTrailDeviationTypeEnumValues() []TrailDeviationTypeEnum {
	values := make([]TrailDeviationTypeEnum, 0)
	for _, v := range mappingTrailDeviationTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetTrailDeviationTypeEnumStringValues Enumerates the set of values in String for TrailDeviationTypeEnum
func GetTrailDeviationTypeEnumStringValues() []string {
	return []string{
		"RETENTION_WINDOW_EXCEEDED",
		"START_DATE_DEVIATION",
		"STATUS_DEVIATION",
		"AUTO_PURGE_DEVIATION",
		"UPDATE_LAST_ARCHIVAL_TIME_DEVIATION",
	}
}

// GetMappingTrailDeviationTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingTrailDeviationTypeEnum(val string) (TrailDeviationTypeEnum, bool) {
	enum, ok := mappingTrailDeviationTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
