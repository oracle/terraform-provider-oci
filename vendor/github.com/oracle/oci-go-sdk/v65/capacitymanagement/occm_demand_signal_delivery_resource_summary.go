// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// OCI Control Center Capacity Management API
//
// OCI Control Center (OCC) Capacity Management enables you to manage capacity requests in realms where OCI Control Center Capacity Management is available. For more information, see OCI Control Center (https://docs.oracle.com/iaas/Content/control-center/home.htm).
//

package capacitymanagement

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// OccmDemandSignalDeliveryResourceSummary Confirmed historical delivered capacity with saved ownership and event correlation.
// Retries do not duplicate records. This is historical supply, not current inventory.
// Return every top-level property, using JSON null for unknown optional facts.
// The supply timestamp is always present and non-null. Resource properties contain
// only the capacity allocation identifier and delivered quantity. Entries require an
// authoritative capacity allocation identifier and a positive delivered quantity.
type OccmDemandSignalDeliveryResourceSummary struct {

	// The owning customer compartment OCID.
	CompartmentId *string `mandatory:"true" json:"compartmentId"`

	// The exact demand signal OCID fulfilled by this resource.
	DemandSignalId *string `mandatory:"true" json:"demandSignalId"`

	// The exact demand signal item OCID fulfilled by this resource.
	DemandSignalItemId *string `mandatory:"true" json:"demandSignalItemId"`

	// The demand signal delivery OCID attributed by the confirmed supply.
	DemandSignalDeliveryId *string `mandatory:"true" json:"demandSignalDeliveryId"`

	ResourceProperties *OccmDemandSignalDeliveryResourceProperties `mandatory:"true" json:"resourceProperties"`

	// The authoritative date and time the resource became available for use by the customer,
	// in RFC 3339 UTC format. Read DELIVERY_HANDOVER_TIME, which is actual resource availability. Never substitute notification or record receipt time. Missing saved supply time is an internal data error; the API returns 500 rather than substituting another timestamp.
	TimeSupplied *common.SDKTime `mandatory:"true" json:"timeSupplied"`

	// The associated saved movement instruction, when one exists.
	CapacityMoveRequestId *string `mandatory:"false" json:"capacityMoveRequestId"`

	// The authoritative region where the resource became available to the customer.
	Region *string `mandatory:"false" json:"region"`

	// The customer-visible availability domain where the supplied resource is available, when applicable.
	AvailabilityDomain *string `mandatory:"false" json:"availabilityDomain"`

	// System tags for this resource. Each key is predefined and scoped to a namespace.
	// Example: `{"orcl-cloud": {"free-tier-retained": "true"}}`
	SystemTags map[string]map[string]interface{} `mandatory:"false" json:"systemTags"`
}

func (m OccmDemandSignalDeliveryResourceSummary) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m OccmDemandSignalDeliveryResourceSummary) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
