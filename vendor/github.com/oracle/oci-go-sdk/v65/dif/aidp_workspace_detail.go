// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// DataIntelligences Control Plane API
//
// Use the DataIntelligences Control Plane API to manage dataIntelligences.
//

package dif

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// AidpWorkspaceDetail Workspace configuration to create or update an AIDP workspace.
type AidpWorkspaceDetail struct {

	// Workspace name.
	Name *string `mandatory:"true" json:"name"`

	// Workspace action. Allowed values are "CREATE" or "UPDATE".
	Action WorkflowActionEnum `mandatory:"true" json:"action"`

	// Object storage path for environment-specific information. Format is `oci://<bucket_name>@<namespace>/<env objects path>`.
	EnvConfigsObjectStoragePath *string `mandatory:"false" json:"envConfigsObjectStoragePath"`

	WorkspaceDetails *AidpWorkspaceConfigDetail `mandatory:"false" json:"workspaceDetails"`
}

func (m AidpWorkspaceDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m AidpWorkspaceDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingWorkflowActionEnum(string(m.Action)); !ok && m.Action != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Action: %s. Supported values are: %s.", m.Action, strings.Join(GetWorkflowActionEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
