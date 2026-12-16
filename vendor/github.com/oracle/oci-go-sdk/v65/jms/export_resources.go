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

// ExportResourcesEnum Enum with underlying type: string
type ExportResourcesEnum string

// Set of constants representing the allowable values for ExportResourcesEnum
const (
	ExportResourcesManagedInstance                               ExportResourcesEnum = "MANAGED_INSTANCE"
	ExportResourcesManagedInstancePlusJavaRuntime                ExportResourcesEnum = "MANAGED_INSTANCE_PLUS_JAVA_RUNTIME"
	ExportResourcesManagedInstancePlusJavaRuntimePlusApplication ExportResourcesEnum = "MANAGED_INSTANCE_PLUS_JAVA_RUNTIME_PLUS_APPLICATION"
	ExportResourcesManagedInstanceJavaRuntimeApplicationLibrary  ExportResourcesEnum = "MANAGED_INSTANCE_JAVA_RUNTIME_APPLICATION_LIBRARY"
	ExportResourcesUnhealthyManagedInstances                     ExportResourcesEnum = "UNHEALTHY_MANAGED_INSTANCES"
)

var mappingExportResourcesEnum = map[string]ExportResourcesEnum{
	"MANAGED_INSTANCE":                                    ExportResourcesManagedInstance,
	"MANAGED_INSTANCE_PLUS_JAVA_RUNTIME":                  ExportResourcesManagedInstancePlusJavaRuntime,
	"MANAGED_INSTANCE_PLUS_JAVA_RUNTIME_PLUS_APPLICATION": ExportResourcesManagedInstancePlusJavaRuntimePlusApplication,
	"MANAGED_INSTANCE_JAVA_RUNTIME_APPLICATION_LIBRARY":   ExportResourcesManagedInstanceJavaRuntimeApplicationLibrary,
	"UNHEALTHY_MANAGED_INSTANCES":                         ExportResourcesUnhealthyManagedInstances,
}

var mappingExportResourcesEnumLowerCase = map[string]ExportResourcesEnum{
	"managed_instance":                                    ExportResourcesManagedInstance,
	"managed_instance_plus_java_runtime":                  ExportResourcesManagedInstancePlusJavaRuntime,
	"managed_instance_plus_java_runtime_plus_application": ExportResourcesManagedInstancePlusJavaRuntimePlusApplication,
	"managed_instance_java_runtime_application_library":   ExportResourcesManagedInstanceJavaRuntimeApplicationLibrary,
	"unhealthy_managed_instances":                         ExportResourcesUnhealthyManagedInstances,
}

// GetExportResourcesEnumValues Enumerates the set of values for ExportResourcesEnum
func GetExportResourcesEnumValues() []ExportResourcesEnum {
	values := make([]ExportResourcesEnum, 0)
	for _, v := range mappingExportResourcesEnum {
		values = append(values, v)
	}
	return values
}

// GetExportResourcesEnumStringValues Enumerates the set of values in String for ExportResourcesEnum
func GetExportResourcesEnumStringValues() []string {
	return []string{
		"MANAGED_INSTANCE",
		"MANAGED_INSTANCE_PLUS_JAVA_RUNTIME",
		"MANAGED_INSTANCE_PLUS_JAVA_RUNTIME_PLUS_APPLICATION",
		"MANAGED_INSTANCE_JAVA_RUNTIME_APPLICATION_LIBRARY",
		"UNHEALTHY_MANAGED_INSTANCES",
	}
}

// GetMappingExportResourcesEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingExportResourcesEnum(val string) (ExportResourcesEnum, bool) {
	enum, ok := mappingExportResourcesEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
