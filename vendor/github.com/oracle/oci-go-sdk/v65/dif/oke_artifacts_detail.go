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

// OkeArtifactsDetail Detail to deploy artifacts for OKE service.
type OkeArtifactsDetail struct {

	// Instance id of the existing OKE instance for artifact deployment.
	InstanceId *string `mandatory:"true" json:"instanceId"`

	// List of kubernetes secrets to create or update in the namespace-name of the target cluster. Each entry source secret values from OCI vault.
	Secrets []SecretDetail `mandatory:"false" json:"secrets"`

	// Object storage path for the deployment manifest.
	ManifestObjectStoragePath *string `mandatory:"false" json:"manifestObjectStoragePath"`

	// Helm chart action for this OKE artifact deployment. This field is required when helmChartDetails is provided, and helmChartDetails is required when this field is provided. Omit both fields for a non-Helm OKE artifact deployment.
	Action OkeArtifactActionEnum `mandatory:"false" json:"action,omitempty"`

	// Helm charts to create or delete as independent Helm releases. This field is required when action is provided, and action is required when this field is provided. Omit both fields for a non-Helm OKE artifact deployment. Each releaseName must be unique within this list. The releaseName is used as the Helm release name. Helm charts may be deployed in parallel.
	HelmChartDetails []HelmChartDetails `mandatory:"false" json:"helmChartDetails"`

	// Component overrides for stack specific parameters applied during artifact template rendering.
	ComponentValueOverrides []ComponentValueOverride `mandatory:"false" json:"componentValueOverrides"`
}

func (m OkeArtifactsDetail) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m OkeArtifactsDetail) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingOkeArtifactActionEnum(string(m.Action)); !ok && m.Action != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Action: %s. Supported values are: %s.", m.Action, strings.Join(GetOkeArtifactActionEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
