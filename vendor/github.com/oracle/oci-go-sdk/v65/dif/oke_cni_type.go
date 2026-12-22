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

// OkeCniTypeEnum Enum with underlying type: string
type OkeCniTypeEnum string

// Set of constants representing the allowable values for OkeCniTypeEnum
const (
	OkeCniTypeOciVcnIpNative OkeCniTypeEnum = "OCI_VCN_IP_NATIVE"
	OkeCniTypeFlannelOverlay OkeCniTypeEnum = "FLANNEL_OVERLAY"
)

var mappingOkeCniTypeEnum = map[string]OkeCniTypeEnum{
	"OCI_VCN_IP_NATIVE": OkeCniTypeOciVcnIpNative,
	"FLANNEL_OVERLAY":   OkeCniTypeFlannelOverlay,
}

var mappingOkeCniTypeEnumLowerCase = map[string]OkeCniTypeEnum{
	"oci_vcn_ip_native": OkeCniTypeOciVcnIpNative,
	"flannel_overlay":   OkeCniTypeFlannelOverlay,
}

// GetOkeCniTypeEnumValues Enumerates the set of values for OkeCniTypeEnum
func GetOkeCniTypeEnumValues() []OkeCniTypeEnum {
	values := make([]OkeCniTypeEnum, 0)
	for _, v := range mappingOkeCniTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetOkeCniTypeEnumStringValues Enumerates the set of values in String for OkeCniTypeEnum
func GetOkeCniTypeEnumStringValues() []string {
	return []string{
		"OCI_VCN_IP_NATIVE",
		"FLANNEL_OVERLAY",
	}
}

// GetMappingOkeCniTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingOkeCniTypeEnum(val string) (OkeCniTypeEnum, bool) {
	enum, ok := mappingOkeCniTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
