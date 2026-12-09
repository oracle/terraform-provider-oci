// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Data Safe API
//
// APIs for using Oracle Data Safe.
//

package datasafe

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// CreateSecurityPolicyDeploymentDetails Details to create the security policy deployment.
type CreateSecurityPolicyDeploymentDetails struct {

	// The OCID of the compartment in which to create the unified audit policy.
	CompartmentId *string `mandatory:"true" json:"compartmentId"`

	// The OCID of the target where the security policy is deployed.
	TargetId *string `mandatory:"true" json:"targetId"`

	// Indicates whether the security policy deployment is for a target database or a target database group.
	TargetType SecurityPolicyDeploymentTargetTypeEnum `mandatory:"true" json:"targetType"`

	// The OCID of the security policy corresponding to the security policy deployment.
	SecurityPolicyId *string `mandatory:"true" json:"securityPolicyId"`

	// The display name of the security policy deployment. The name does not have to be unique, and it is changeable.
	DisplayName *string `mandatory:"false" json:"displayName"`

	// The description of the security policy.
	Description *string `mandatory:"false" json:"description"`

	// Specifies the policy conditions that can be overridden on the target during deployment.
	OverridePolicyConditions []SecurityPolicyDeploymentOverridePolicyConditionEnum `mandatory:"false" json:"overridePolicyConditions,omitempty"`

	// Free-form tags for this resource. Each tag is a simple key-value pair with no predefined name, type, or namespace. For more information, see Resource Tags (https://docs.oracle.com/iaas/Content/General/Concepts/resourcetags.htm)
	// Example: `{"Department": "Finance"}`
	FreeformTags map[string]string `mandatory:"false" json:"freeformTags"`

	// Defined tags for this resource. Each key is predefined and scoped to a namespace. For more information, see Resource Tags (https://docs.oracle.com/iaas/Content/General/Concepts/resourcetags.htm)
	// Example: `{"Operations": {"CostCenter": "42"}}`
	DefinedTags map[string]map[string]interface{} `mandatory:"false" json:"definedTags"`
}

func (m CreateSecurityPolicyDeploymentDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m CreateSecurityPolicyDeploymentDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingSecurityPolicyDeploymentTargetTypeEnum(string(m.TargetType)); !ok && m.TargetType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for TargetType: %s. Supported values are: %s.", m.TargetType, strings.Join(GetSecurityPolicyDeploymentTargetTypeEnumStringValues(), ",")))
	}

	for _, val := range m.OverridePolicyConditions {
		if _, ok := GetMappingSecurityPolicyDeploymentOverridePolicyConditionEnum(string(val)); !ok && val != "" {
			errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for OverridePolicyConditions: %s. Supported values are: %s.", val, strings.Join(GetSecurityPolicyDeploymentOverridePolicyConditionEnumStringValues(), ",")))
		}
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
