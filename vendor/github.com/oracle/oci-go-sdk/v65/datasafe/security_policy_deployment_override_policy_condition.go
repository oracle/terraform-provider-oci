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

// SecurityPolicyDeploymentOverridePolicyConditionEnum Enum with underlying type: string
type SecurityPolicyDeploymentOverridePolicyConditionEnum string

// Set of constants representing the allowable values for SecurityPolicyDeploymentOverridePolicyConditionEnum
const (
	SecurityPolicyDeploymentOverridePolicyConditionUnifiedAuditPolicy SecurityPolicyDeploymentOverridePolicyConditionEnum = "UNIFIED_AUDIT_POLICY"
)

var mappingSecurityPolicyDeploymentOverridePolicyConditionEnum = map[string]SecurityPolicyDeploymentOverridePolicyConditionEnum{
	"UNIFIED_AUDIT_POLICY": SecurityPolicyDeploymentOverridePolicyConditionUnifiedAuditPolicy,
}

var mappingSecurityPolicyDeploymentOverridePolicyConditionEnumLowerCase = map[string]SecurityPolicyDeploymentOverridePolicyConditionEnum{
	"unified_audit_policy": SecurityPolicyDeploymentOverridePolicyConditionUnifiedAuditPolicy,
}

// GetSecurityPolicyDeploymentOverridePolicyConditionEnumValues Enumerates the set of values for SecurityPolicyDeploymentOverridePolicyConditionEnum
func GetSecurityPolicyDeploymentOverridePolicyConditionEnumValues() []SecurityPolicyDeploymentOverridePolicyConditionEnum {
	values := make([]SecurityPolicyDeploymentOverridePolicyConditionEnum, 0)
	for _, v := range mappingSecurityPolicyDeploymentOverridePolicyConditionEnum {
		values = append(values, v)
	}
	return values
}

// GetSecurityPolicyDeploymentOverridePolicyConditionEnumStringValues Enumerates the set of values in String for SecurityPolicyDeploymentOverridePolicyConditionEnum
func GetSecurityPolicyDeploymentOverridePolicyConditionEnumStringValues() []string {
	return []string{
		"UNIFIED_AUDIT_POLICY",
	}
}

// GetMappingSecurityPolicyDeploymentOverridePolicyConditionEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingSecurityPolicyDeploymentOverridePolicyConditionEnum(val string) (SecurityPolicyDeploymentOverridePolicyConditionEnum, bool) {
	enum, ok := mappingSecurityPolicyDeploymentOverridePolicyConditionEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
