// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

package capacitymanagement

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"net/http"
	"strings"
)

// GetOccmDemandSignalDeliveryFulfillmentRequest wrapper for the GetOccmDemandSignalDeliveryFulfillment operation
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/GetOccmDemandSignalDeliveryFulfillment.go.html to see an example of how to use GetOccmDemandSignalDeliveryFulfillmentRequest.
type GetOccmDemandSignalDeliveryFulfillmentRequest struct {

	// The OCID of the demand signal delivery.
	OccmDemandSignalDeliveryId *string `mandatory:"true" contributesTo:"path" name:"occmDemandSignalDeliveryId"`

	// The client request ID for tracing. The only valid characters for request IDs are letters, numbers,
	// underscore, and dash.
	OpcRequestId *string `mandatory:"false" contributesTo:"header" name:"opc-request-id"`

	// Metadata about the request. This information will not be transmitted to the service, but
	// represents information that the SDK will consume to drive retry behavior.
	RequestMetadata common.RequestMetadata
}

func (request GetOccmDemandSignalDeliveryFulfillmentRequest) String() string {
	return common.PointerString(request)
}

// HTTPRequest implements the OCIRequest interface
func (request GetOccmDemandSignalDeliveryFulfillmentRequest) HTTPRequest(method, path string, binaryRequestBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (http.Request, error) {

	_, err := request.ValidateEnumValue()
	if err != nil {
		return http.Request{}, err
	}
	return common.MakeDefaultHTTPRequestWithTaggedStructAndExtraHeaders(method, path, request, extraHeaders)
}

// BinaryRequestBody implements the OCIRequest interface
func (request GetOccmDemandSignalDeliveryFulfillmentRequest) BinaryRequestBody() (*common.OCIReadSeekCloser, bool) {

	return nil, false

}

// RetryPolicy implements the OCIRetryableRequest interface. This retrieves the specified retry policy.
func (request GetOccmDemandSignalDeliveryFulfillmentRequest) RetryPolicy() *common.RetryPolicy {
	return request.RequestMetadata.RetryPolicy
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (request GetOccmDemandSignalDeliveryFulfillmentRequest) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// GetOccmDemandSignalDeliveryFulfillmentResponse wrapper for the GetOccmDemandSignalDeliveryFulfillment operation
type GetOccmDemandSignalDeliveryFulfillmentResponse struct {

	// The underlying http response
	RawResponse *http.Response

	// The OccmDemandSignalDeliveryFulfillment instance
	OccmDemandSignalDeliveryFulfillment `presentIn:"body"`

	// The request ID for tracing.
	OpcRequestId *string `presentIn:"header" name:"opc-request-id"`
}

func (response GetOccmDemandSignalDeliveryFulfillmentResponse) String() string {
	return common.PointerString(response)
}

// HTTPResponse implements the OCIResponse interface
func (response GetOccmDemandSignalDeliveryFulfillmentResponse) HTTPResponse() *http.Response {
	return response.RawResponse
}
