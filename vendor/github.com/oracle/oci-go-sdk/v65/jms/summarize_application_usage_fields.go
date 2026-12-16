// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Java Management Service Fleets API
//
// The APIs for the Fleet Management (https://docs.oracle.com/en-us/iaas/jms/doc/fleet-management.html) feature of Java Management Service to monitor and manage the usage of Java in your enterprise. Use these APIs to manage fleets, configure managed instances to report to fleets, and gain insights into the Java workloads running on these instances by carrying out basic and advanced features.
// The Java Management Service Fleets API provides both IPv4 and dual-stack (IPv4 and IPv6) endpoints.
// Use the IPv4 endpoint if your environment supports IPv4 only.
// Use the dual-stack endpoint if you want to connect over IPv6 while maintaining compatibility with IPv4.
// Dual-stack endpoints are identified by .ds. in the endpoint hostname.
//

package jms

import (
	"strings"
)

// SummarizeApplicationUsageFieldsEnum Enum with underlying type: string
type SummarizeApplicationUsageFieldsEnum string

// Set of constants representing the allowable values for SummarizeApplicationUsageFieldsEnum
const (
	SummarizeApplicationUsageFieldsApproximateJreCount             SummarizeApplicationUsageFieldsEnum = "approximateJreCount"
	SummarizeApplicationUsageFieldsApproximateInstallationCount    SummarizeApplicationUsageFieldsEnum = "approximateInstallationCount"
	SummarizeApplicationUsageFieldsApproximateManagedInstanceCount SummarizeApplicationUsageFieldsEnum = "approximateManagedInstanceCount"
)

var mappingSummarizeApplicationUsageFieldsEnum = map[string]SummarizeApplicationUsageFieldsEnum{
	"approximateJreCount":             SummarizeApplicationUsageFieldsApproximateJreCount,
	"approximateInstallationCount":    SummarizeApplicationUsageFieldsApproximateInstallationCount,
	"approximateManagedInstanceCount": SummarizeApplicationUsageFieldsApproximateManagedInstanceCount,
}

var mappingSummarizeApplicationUsageFieldsEnumLowerCase = map[string]SummarizeApplicationUsageFieldsEnum{
	"approximatejrecount":             SummarizeApplicationUsageFieldsApproximateJreCount,
	"approximateinstallationcount":    SummarizeApplicationUsageFieldsApproximateInstallationCount,
	"approximatemanagedinstancecount": SummarizeApplicationUsageFieldsApproximateManagedInstanceCount,
}

// GetSummarizeApplicationUsageFieldsEnumValues Enumerates the set of values for SummarizeApplicationUsageFieldsEnum
func GetSummarizeApplicationUsageFieldsEnumValues() []SummarizeApplicationUsageFieldsEnum {
	values := make([]SummarizeApplicationUsageFieldsEnum, 0)
	for _, v := range mappingSummarizeApplicationUsageFieldsEnum {
		values = append(values, v)
	}
	return values
}

// GetSummarizeApplicationUsageFieldsEnumStringValues Enumerates the set of values in String for SummarizeApplicationUsageFieldsEnum
func GetSummarizeApplicationUsageFieldsEnumStringValues() []string {
	return []string{
		"approximateJreCount",
		"approximateInstallationCount",
		"approximateManagedInstanceCount",
	}
}

// GetMappingSummarizeApplicationUsageFieldsEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingSummarizeApplicationUsageFieldsEnum(val string) (SummarizeApplicationUsageFieldsEnum, bool) {
	enum, ok := mappingSummarizeApplicationUsageFieldsEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
