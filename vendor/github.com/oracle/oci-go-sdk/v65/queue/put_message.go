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

// PutMessage A message that has been published to a queue.
type PutMessage struct {

	// The ID of the message.
	Id *int64 `mandatory:"true" json:"id"`

	// For FIFO queues, the sequence number assigned to this message within its channel.
	// Sequence numbers increase for newly inserted messages in the same queue and channel and remain stable for the lifetime of each message. They do not define an order across channels.
	// Newly inserted FIFO messages consume new sequence numbers in request order.
	// Deduplicated FIFO messages return the existing sequence number of the matching message and do not consume a new sequence number.
	SequenceNumber *int64 `mandatory:"false" json:"sequenceNumber"`

	// For FIFO queues, indicates whether this message entry was deduplicated against an existing message.
	// A deduplicated entry is not an error and returns the existing message identifier and sequence number.
	IsDeduplicated *bool `mandatory:"false" json:"isDeduplicated"`

	// The time after which the message will be automatically deleted, expressed in RFC 3339 (https://tools.ietf.org/rfc/rfc3339) timestamp format.
	// Example: `2018-04-20T00:00:07.405Z`
	ExpireAfter *common.SDKTime `mandatory:"false" json:"expireAfter"`
}

func (m PutMessage) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m PutMessage) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
