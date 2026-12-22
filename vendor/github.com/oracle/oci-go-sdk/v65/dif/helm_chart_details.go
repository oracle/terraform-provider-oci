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

// HelmChartDetails Helm chart release details for an OKE create or delete operation.
type HelmChartDetails struct {

	// Helm release name. This value must be unique within the containing helmChartDetails list and is used to match componentValueOverrides.componentName.
	ReleaseName *string `mandatory:"true" json:"releaseName"`

	// Version-pinned Oracle Cloud Infrastructure Registry Helm chart reference. This field is required when the containing OKE artifact action is CREATE. The URI scheme prefix is optional. The reference must include an explicit version tag, for example oci://phx.ocir.io/namespace/repository/chart:2026.06.0-develop-49.
	ImageUrl *string `mandatory:"false" json:"imageUrl"`
}

func (m HelmChartDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m HelmChartDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
