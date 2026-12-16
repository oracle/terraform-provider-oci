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
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// ExportDataFilters Filters applied when exporting data
type ExportDataFilters struct {

	// List of Java versions to filter by
	JavaVersions []string `mandatory:"false" json:"javaVersions"`

	// List of Java major versions to filter by
	JavaMajorVersions []string `mandatory:"false" json:"javaMajorVersions"`

	// List of Java vendors to filter by
	JavaVendors []string `mandatory:"false" json:"javaVendors"`

	// List of application names to filter by exact match
	ApplicationNameEqualTo []string `mandatory:"false" json:"applicationNameEqualTo"`

	// List of application names to filter by partial match
	ApplicationNameContains []string `mandatory:"false" json:"applicationNameContains"`

	// List of application labels to filter by exact match
	ApplicationLabels []string `mandatory:"false" json:"applicationLabels"`

	// The security statuses of the Java Runtime
	SecurityStatuses []JreSecurityStatusEnum `mandatory:"false" json:"securityStatuses,omitempty"`

	// List of library names to filter by exact match
	LibraryNameEqualTo []string `mandatory:"false" json:"libraryNameEqualTo"`

	// List of library names to filter by partial match
	LibraryNameContains []string `mandatory:"false" json:"libraryNameContains"`

	// List of vulnerability keys to filter by exact match
	VulnerabilityKeyEqualTo []string `mandatory:"false" json:"vulnerabilityKeyEqualTo"`

	// List of vulnerability keys to filter by partial match
	VulnerabilityKeyContains []string `mandatory:"false" json:"vulnerabilityKeyContains"`

	// Common Vulnerability Scoring System (CVSS) Score reported by the analysis for each vulnerability per library.
	CvssScoreGreaterThan *float32 `mandatory:"false" json:"cvssScoreGreaterThan"`

	// Common Vulnerability Scoring System (CVSS) Score reported by the analysis for each vulnerability per library.
	CvssScoreLessThan *float32 `mandatory:"false" json:"cvssScoreLessThan"`
}

func (m ExportDataFilters) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m ExportDataFilters) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	for _, val := range m.SecurityStatuses {
		if _, ok := GetMappingJreSecurityStatusEnum(string(val)); !ok && val != "" {
			errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SecurityStatuses: %s. Supported values are: %s.", val, strings.Join(GetJreSecurityStatusEnumStringValues(), ",")))
		}
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
