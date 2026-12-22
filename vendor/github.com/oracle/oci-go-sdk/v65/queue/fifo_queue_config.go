// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// Queue API
//
// Use the Queue API to produce and consume messages, create queues, and manage related items. For more information, see Queue (https://docs.oracle.com/iaas/Content/queue/overview.htm).
//

package queue

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// FifoQueueConfig FIFO-specific configuration selected at creation and immutable after creation. This field is only applicable when `queueType` is `FIFO`.
type FifoQueueConfig struct {

	// If TRUE, deduplication is derived from the message payload when a deduplication id is not provided. This setting is immutable after creation.
	IsContentBasedDedupEnabled FifoQueueConfigIsContentBasedDedupEnabledEnum `mandatory:"false" json:"isContentBasedDedupEnabled,omitempty"`

	// The deduplication window for FIFO queues, in seconds. This setting is immutable after creation.
	DeduplicationWindowSeconds *int `mandatory:"false" json:"deduplicationWindowSeconds"`

	// The maximum number of in-flight messages per channel for a single-message receive. The only supported value is 1.
	// GetMessages can return one ordered batch of up to limit messages from an idle channel, even when limit exceeds this setting.
	// No further messages can be received from that channel until all messages from the batch have left the in-flight state, for example through deletion or visibility expiry.
	MaxInflightPerChannel *int `mandatory:"false" json:"maxInflightPerChannel"`
}

func (m FifoQueueConfig) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m FifoQueueConfig) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingFifoQueueConfigIsContentBasedDedupEnabledEnum(string(m.IsContentBasedDedupEnabled)); !ok && m.IsContentBasedDedupEnabled != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for IsContentBasedDedupEnabled: %s. Supported values are: %s.", m.IsContentBasedDedupEnabled, strings.Join(GetFifoQueueConfigIsContentBasedDedupEnabledEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// FifoQueueConfigIsContentBasedDedupEnabledEnum Enum with underlying type: string
type FifoQueueConfigIsContentBasedDedupEnabledEnum string

// Set of constants representing the allowable values for FifoQueueConfigIsContentBasedDedupEnabledEnum
const (
	FifoQueueConfigIsContentBasedDedupEnabledTrue  FifoQueueConfigIsContentBasedDedupEnabledEnum = "TRUE"
	FifoQueueConfigIsContentBasedDedupEnabledFalse FifoQueueConfigIsContentBasedDedupEnabledEnum = "FALSE"
)

var mappingFifoQueueConfigIsContentBasedDedupEnabledEnum = map[string]FifoQueueConfigIsContentBasedDedupEnabledEnum{
	"TRUE":  FifoQueueConfigIsContentBasedDedupEnabledTrue,
	"FALSE": FifoQueueConfigIsContentBasedDedupEnabledFalse,
}

var mappingFifoQueueConfigIsContentBasedDedupEnabledEnumLowerCase = map[string]FifoQueueConfigIsContentBasedDedupEnabledEnum{
	"true":  FifoQueueConfigIsContentBasedDedupEnabledTrue,
	"false": FifoQueueConfigIsContentBasedDedupEnabledFalse,
}

// GetFifoQueueConfigIsContentBasedDedupEnabledEnumValues Enumerates the set of values for FifoQueueConfigIsContentBasedDedupEnabledEnum
func GetFifoQueueConfigIsContentBasedDedupEnabledEnumValues() []FifoQueueConfigIsContentBasedDedupEnabledEnum {
	values := make([]FifoQueueConfigIsContentBasedDedupEnabledEnum, 0)
	for _, v := range mappingFifoQueueConfigIsContentBasedDedupEnabledEnum {
		values = append(values, v)
	}
	return values
}

// GetFifoQueueConfigIsContentBasedDedupEnabledEnumStringValues Enumerates the set of values in String for FifoQueueConfigIsContentBasedDedupEnabledEnum
func GetFifoQueueConfigIsContentBasedDedupEnabledEnumStringValues() []string {
	return []string{
		"TRUE",
		"FALSE",
	}
}

// GetMappingFifoQueueConfigIsContentBasedDedupEnabledEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingFifoQueueConfigIsContentBasedDedupEnabledEnum(val string) (FifoQueueConfigIsContentBasedDedupEnabledEnum, bool) {
	enum, ok := mappingFifoQueueConfigIsContentBasedDedupEnabledEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
