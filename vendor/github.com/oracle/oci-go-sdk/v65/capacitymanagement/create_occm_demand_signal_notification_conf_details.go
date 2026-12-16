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

// CreateOccmDemandSignalNotificationConfDetails Details about the different fields required for creating OCC demand signal notification configuration.
type CreateOccmDemandSignalNotificationConfDetails struct {

	// The OCID of the compartment or tenancy that will own this notification configuration.
	// Required for authorization and immutable after creation. This is separate
	// from topicCompartmentId, which identifies the destination ONS topic's compartment.
	CompartmentId *string `mandatory:"true" json:"compartmentId"`

	// Customer topic region
	Region *string `mandatory:"true" json:"region"`

	// The OCID of the compartment containing the destination ONS topic.
	// This is separate from the notification configuration's owning tenancy.
	TopicCompartmentId *string `mandatory:"true" json:"topicCompartmentId"`

	// Customer topic OCID
	TopicId *string `mandatory:"true" json:"topicId"`

	// Notification type
	// CAPACITY_AVAILABLE -> Notification about capacity availability changes
	// DELIVERY_SCHEDULE_UPDATES -> Notification about delivery schedule updates
	// DEMAND_SIGNAL_ITEM_UPDATES -> Notifications about demand signal item updates
	// DEMAND_SIGNAL_UPDATES -> Notifications about demand signal updates
	NotificationType OccmDemandSignalNotificationConfNotificationTypeEnum `mandatory:"true" json:"notificationType"`

	// Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only.
	// Example: `{"bar-key": "value"}`
	FreeformTags map[string]string `mandatory:"false" json:"freeformTags"`

	// Defined tags for this resource. Each key is predefined and scoped to a namespace.
	// Example: `{"foo-namespace": {"bar-key": "value"}}`
	DefinedTags map[string]map[string]interface{} `mandatory:"false" json:"definedTags"`
}

func (m CreateOccmDemandSignalNotificationConfDetails) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m CreateOccmDemandSignalNotificationConfDetails) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingOccmDemandSignalNotificationConfNotificationTypeEnum(string(m.NotificationType)); !ok && m.NotificationType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for NotificationType: %s. Supported values are: %s.", m.NotificationType, strings.Join(GetOccmDemandSignalNotificationConfNotificationTypeEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
