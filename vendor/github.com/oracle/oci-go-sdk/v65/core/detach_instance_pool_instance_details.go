// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Core Services API
//
// Use the Core Services API to manage resources such as virtual cloud networks (VCNs),
// compute instances, and block storage volumes. For more information, see the console
// documentation for the Networking (https://docs.oracle.com/iaas/Content/Network/Concepts/overview.htm),
// Compute (https://docs.oracle.com/iaas/Content/Compute/Concepts/computeoverview.htm), and
// Block Volume (https://docs.oracle.com/iaas/Content/Block/Concepts/overview.htm) services.
// The required permissions are documented in the
// Details for the Core Services (https://docs.oracle.com/iaas/Content/Identity/Reference/corepolicyreference.htm) article.
// The Core Services API provides both IPv4-only and dual-stack (IPv4 and IPv6) endpoints. By default, OCI-published SDKs and the CLI use IPv4-only endpoints.
// Use a dual-stack endpoint to connect over IPv6 while retaining IPv4 compatibility.
// Dual-stack endpoints use the following format: https://{service}.{region}.ds.oci.{secondLevelDomain}.
//

package core

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// DetachInstancePoolInstanceDetails An instance that is to be detached from an instance pool.
type DetachInstancePoolInstanceDetails struct {

	// The OCID (https://docs.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the instance.
	InstanceId *string `mandatory:"true" json:"instanceId"`

	// Whether to decrease the size of the instance pool when the instance is detached. If `true`, the
	// pool size is decreased. If `false`, the pool will provision a new, replacement instance
	// using the pool's instance configuration as a template. Default is `true`.
	IsDecrementSize *bool `mandatory:"false" json:"isDecrementSize"`

	// Whether to permanently terminate (delete) the instance and its attached boot volume
	// when detaching it from the instance pool. Default is `false`.
	IsAutoTerminate *bool `mandatory:"false" json:"isAutoTerminate"`

	// The detach mode. `STANDARD` preserves the existing detach behavior. `RECOVERY` permits
	// recovery detach for an enabled tenancy and an eligible non-running pool instance.
	// Default is `STANDARD`.
	DetachMode DetachInstancePoolInstanceDetailsDetachModeEnum `mandatory:"false" json:"detachMode,omitempty"`
}

func (m DetachInstancePoolInstanceDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m DetachInstancePoolInstanceDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingDetachInstancePoolInstanceDetailsDetachModeEnum(string(m.DetachMode)); !ok && m.DetachMode != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for DetachMode: %s. Supported values are: %s.", m.DetachMode, strings.Join(GetDetachInstancePoolInstanceDetailsDetachModeEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// DetachInstancePoolInstanceDetailsDetachModeEnum Enum with underlying type: string
type DetachInstancePoolInstanceDetailsDetachModeEnum string

// Set of constants representing the allowable values for DetachInstancePoolInstanceDetailsDetachModeEnum
const (
	DetachInstancePoolInstanceDetailsDetachModeStandard DetachInstancePoolInstanceDetailsDetachModeEnum = "STANDARD"
	DetachInstancePoolInstanceDetailsDetachModeRecovery DetachInstancePoolInstanceDetailsDetachModeEnum = "RECOVERY"
)

var mappingDetachInstancePoolInstanceDetailsDetachModeEnum = map[string]DetachInstancePoolInstanceDetailsDetachModeEnum{
	"STANDARD": DetachInstancePoolInstanceDetailsDetachModeStandard,
	"RECOVERY": DetachInstancePoolInstanceDetailsDetachModeRecovery,
}

var mappingDetachInstancePoolInstanceDetailsDetachModeEnumLowerCase = map[string]DetachInstancePoolInstanceDetailsDetachModeEnum{
	"standard": DetachInstancePoolInstanceDetailsDetachModeStandard,
	"recovery": DetachInstancePoolInstanceDetailsDetachModeRecovery,
}

// GetDetachInstancePoolInstanceDetailsDetachModeEnumValues Enumerates the set of values for DetachInstancePoolInstanceDetailsDetachModeEnum
func GetDetachInstancePoolInstanceDetailsDetachModeEnumValues() []DetachInstancePoolInstanceDetailsDetachModeEnum {
	values := make([]DetachInstancePoolInstanceDetailsDetachModeEnum, 0)
	for _, v := range mappingDetachInstancePoolInstanceDetailsDetachModeEnum {
		values = append(values, v)
	}
	return values
}

// GetDetachInstancePoolInstanceDetailsDetachModeEnumStringValues Enumerates the set of values in String for DetachInstancePoolInstanceDetailsDetachModeEnum
func GetDetachInstancePoolInstanceDetailsDetachModeEnumStringValues() []string {
	return []string{
		"STANDARD",
		"RECOVERY",
	}
}

// GetMappingDetachInstancePoolInstanceDetailsDetachModeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingDetachInstancePoolInstanceDetailsDetachModeEnum(val string) (DetachInstancePoolInstanceDetailsDetachModeEnum, bool) {
	enum, ok := mappingDetachInstancePoolInstanceDetailsDetachModeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
