// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// OCI Control Center Capacity Management API
//
// OCI Control Center (OCC) Capacity Management enables you to manage capacity requests in realms where OCI Control Center Capacity Management is available. For more information, see OCI Control Center (https://docs.oracle.com/iaas/Content/control-center/home.htm).
//

package capacitymanagement

import (
	"strings"
)

// OccmDemandSignalFulfillmentStatusEnum Enum with underlying type: string
type OccmDemandSignalFulfillmentStatusEnum string

// Set of constants representing the allowable values for OccmDemandSignalFulfillmentStatusEnum
const (
	OccmDemandSignalFulfillmentStatusNotCommitted      OccmDemandSignalFulfillmentStatusEnum = "NOT_COMMITTED"
	OccmDemandSignalFulfillmentStatusNotSupplied       OccmDemandSignalFulfillmentStatusEnum = "NOT_SUPPLIED"
	OccmDemandSignalFulfillmentStatusPartiallySupplied OccmDemandSignalFulfillmentStatusEnum = "PARTIALLY_SUPPLIED"
	OccmDemandSignalFulfillmentStatusSupplied          OccmDemandSignalFulfillmentStatusEnum = "SUPPLIED"
)

var mappingOccmDemandSignalFulfillmentStatusEnum = map[string]OccmDemandSignalFulfillmentStatusEnum{
	"NOT_COMMITTED":      OccmDemandSignalFulfillmentStatusNotCommitted,
	"NOT_SUPPLIED":       OccmDemandSignalFulfillmentStatusNotSupplied,
	"PARTIALLY_SUPPLIED": OccmDemandSignalFulfillmentStatusPartiallySupplied,
	"SUPPLIED":           OccmDemandSignalFulfillmentStatusSupplied,
}

var mappingOccmDemandSignalFulfillmentStatusEnumLowerCase = map[string]OccmDemandSignalFulfillmentStatusEnum{
	"not_committed":      OccmDemandSignalFulfillmentStatusNotCommitted,
	"not_supplied":       OccmDemandSignalFulfillmentStatusNotSupplied,
	"partially_supplied": OccmDemandSignalFulfillmentStatusPartiallySupplied,
	"supplied":           OccmDemandSignalFulfillmentStatusSupplied,
}

// GetOccmDemandSignalFulfillmentStatusEnumValues Enumerates the set of values for OccmDemandSignalFulfillmentStatusEnum
func GetOccmDemandSignalFulfillmentStatusEnumValues() []OccmDemandSignalFulfillmentStatusEnum {
	values := make([]OccmDemandSignalFulfillmentStatusEnum, 0)
	for _, v := range mappingOccmDemandSignalFulfillmentStatusEnum {
		values = append(values, v)
	}
	return values
}

// GetOccmDemandSignalFulfillmentStatusEnumStringValues Enumerates the set of values in String for OccmDemandSignalFulfillmentStatusEnum
func GetOccmDemandSignalFulfillmentStatusEnumStringValues() []string {
	return []string{
		"NOT_COMMITTED",
		"NOT_SUPPLIED",
		"PARTIALLY_SUPPLIED",
		"SUPPLIED",
	}
}

// GetMappingOccmDemandSignalFulfillmentStatusEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingOccmDemandSignalFulfillmentStatusEnum(val string) (OccmDemandSignalFulfillmentStatusEnum, bool) {
	enum, ok := mappingOccmDemandSignalFulfillmentStatusEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
