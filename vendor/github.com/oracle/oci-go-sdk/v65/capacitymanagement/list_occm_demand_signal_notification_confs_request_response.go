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

// ListOccmDemandSignalNotificationConfsRequest wrapper for the ListOccmDemandSignalNotificationConfs operation
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalNotificationConfs.go.html to see an example of how to use ListOccmDemandSignalNotificationConfsRequest.
type ListOccmDemandSignalNotificationConfsRequest struct {

	// The ocid of the compartment or tenancy in which resources are to be listed. This will also be used for authorization purposes.
	CompartmentId *string `mandatory:"true" contributesTo:"query" name:"compartmentId"`

	// Filter notification configurations by the notification topic OCID.
	TopicId *string `mandatory:"false" contributesTo:"query" name:"topicId"`

	// Filter notification configurations by the notification type.
	NotificationType OccmDemandSignalNotificationConfNotificationTypeEnum `mandatory:"false" contributesTo:"query" name:"notificationType" omitEmpty:"true"`

	// Filter notification configurations by lifecycle state.
	// When omitted, return configurations in all lifecycle states.
	LifecycleState OccmDemandSignalNotificationConfLifecycleStateEnum `mandatory:"false" contributesTo:"query" name:"lifecycleState" omitEmpty:"true"`

	// The maximum number of items to return.
	Limit *int `mandatory:"false" contributesTo:"query" name:"limit"`

	// A token representing the position at which to start retrieving results. This must come from `opc-next-page` header field of a previous response.
	Page *string `mandatory:"false" contributesTo:"query" name:"page"`

	// The client request ID for tracing. The only valid characters for request IDs are letters, numbers,
	// underscore, and dash.
	OpcRequestId *string `mandatory:"false" contributesTo:"header" name:"opc-request-id"`

	// The sort order to use, either 'ASC' or 'DESC'.
	SortOrder ListOccmDemandSignalNotificationConfsSortOrderEnum `mandatory:"false" contributesTo:"query" name:"sortOrder" omitEmpty:"true"`

	// The field to sort by. Defaults to timeCreated.
	// The default sort order for either timestamp is DESC, newest first.
	SortBy ListOccmDemandSignalNotificationConfsSortByEnum `mandatory:"false" contributesTo:"query" name:"sortBy" omitEmpty:"true"`

	// Metadata about the request. This information will not be transmitted to the service, but
	// represents information that the SDK will consume to drive retry behavior.
	RequestMetadata common.RequestMetadata
}

func (request ListOccmDemandSignalNotificationConfsRequest) String() string {
	return common.PointerString(request)
}

// HTTPRequest implements the OCIRequest interface
func (request ListOccmDemandSignalNotificationConfsRequest) HTTPRequest(method, path string, binaryRequestBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (http.Request, error) {

	_, err := request.ValidateEnumValue()
	if err != nil {
		return http.Request{}, err
	}
	return common.MakeDefaultHTTPRequestWithTaggedStructAndExtraHeaders(method, path, request, extraHeaders)
}

// BinaryRequestBody implements the OCIRequest interface
func (request ListOccmDemandSignalNotificationConfsRequest) BinaryRequestBody() (*common.OCIReadSeekCloser, bool) {

	return nil, false

}

// RetryPolicy implements the OCIRetryableRequest interface. This retrieves the specified retry policy.
func (request ListOccmDemandSignalNotificationConfsRequest) RetryPolicy() *common.RetryPolicy {
	return request.RequestMetadata.RetryPolicy
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (request ListOccmDemandSignalNotificationConfsRequest) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingOccmDemandSignalNotificationConfNotificationTypeEnum(string(request.NotificationType)); !ok && request.NotificationType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for NotificationType: %s. Supported values are: %s.", request.NotificationType, strings.Join(GetOccmDemandSignalNotificationConfNotificationTypeEnumStringValues(), ",")))
	}
	if _, ok := GetMappingOccmDemandSignalNotificationConfLifecycleStateEnum(string(request.LifecycleState)); !ok && request.LifecycleState != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for LifecycleState: %s. Supported values are: %s.", request.LifecycleState, strings.Join(GetOccmDemandSignalNotificationConfLifecycleStateEnumStringValues(), ",")))
	}
	if _, ok := GetMappingListOccmDemandSignalNotificationConfsSortOrderEnum(string(request.SortOrder)); !ok && request.SortOrder != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortOrder: %s. Supported values are: %s.", request.SortOrder, strings.Join(GetListOccmDemandSignalNotificationConfsSortOrderEnumStringValues(), ",")))
	}
	if _, ok := GetMappingListOccmDemandSignalNotificationConfsSortByEnum(string(request.SortBy)); !ok && request.SortBy != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for SortBy: %s. Supported values are: %s.", request.SortBy, strings.Join(GetListOccmDemandSignalNotificationConfsSortByEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// ListOccmDemandSignalNotificationConfsResponse wrapper for the ListOccmDemandSignalNotificationConfs operation
type ListOccmDemandSignalNotificationConfsResponse struct {

	// The underlying http response
	RawResponse *http.Response

	// A list of OccmDemandSignalNotificationConfCollection instances
	OccmDemandSignalNotificationConfCollection `presentIn:"body"`

	// Unique Oracle-assigned identifier for the request. If you need to contact
	// Oracle about a particular request, please provide the request ID.
	OpcRequestId *string `presentIn:"header" name:"opc-request-id"`

	// For pagination of a list of items. When paging through a list, if this header appears in the response,
	// then a partial list might have been returned. Include this value as the `page` parameter for the
	// subsequent GET request to get the next batch of items.
	OpcNextPage *string `presentIn:"header" name:"opc-next-page"`
}

func (response ListOccmDemandSignalNotificationConfsResponse) String() string {
	return common.PointerString(response)
}

// HTTPResponse implements the OCIResponse interface
func (response ListOccmDemandSignalNotificationConfsResponse) HTTPResponse() *http.Response {
	return response.RawResponse
}

// ListOccmDemandSignalNotificationConfsSortOrderEnum Enum with underlying type: string
type ListOccmDemandSignalNotificationConfsSortOrderEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalNotificationConfsSortOrderEnum
const (
	ListOccmDemandSignalNotificationConfsSortOrderAsc  ListOccmDemandSignalNotificationConfsSortOrderEnum = "ASC"
	ListOccmDemandSignalNotificationConfsSortOrderDesc ListOccmDemandSignalNotificationConfsSortOrderEnum = "DESC"
)

var mappingListOccmDemandSignalNotificationConfsSortOrderEnum = map[string]ListOccmDemandSignalNotificationConfsSortOrderEnum{
	"ASC":  ListOccmDemandSignalNotificationConfsSortOrderAsc,
	"DESC": ListOccmDemandSignalNotificationConfsSortOrderDesc,
}

var mappingListOccmDemandSignalNotificationConfsSortOrderEnumLowerCase = map[string]ListOccmDemandSignalNotificationConfsSortOrderEnum{
	"asc":  ListOccmDemandSignalNotificationConfsSortOrderAsc,
	"desc": ListOccmDemandSignalNotificationConfsSortOrderDesc,
}

// GetListOccmDemandSignalNotificationConfsSortOrderEnumValues Enumerates the set of values for ListOccmDemandSignalNotificationConfsSortOrderEnum
func GetListOccmDemandSignalNotificationConfsSortOrderEnumValues() []ListOccmDemandSignalNotificationConfsSortOrderEnum {
	values := make([]ListOccmDemandSignalNotificationConfsSortOrderEnum, 0)
	for _, v := range mappingListOccmDemandSignalNotificationConfsSortOrderEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalNotificationConfsSortOrderEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalNotificationConfsSortOrderEnum
func GetListOccmDemandSignalNotificationConfsSortOrderEnumStringValues() []string {
	return []string{
		"ASC",
		"DESC",
	}
}

// GetMappingListOccmDemandSignalNotificationConfsSortOrderEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalNotificationConfsSortOrderEnum(val string) (ListOccmDemandSignalNotificationConfsSortOrderEnum, bool) {
	enum, ok := mappingListOccmDemandSignalNotificationConfsSortOrderEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// ListOccmDemandSignalNotificationConfsSortByEnum Enum with underlying type: string
type ListOccmDemandSignalNotificationConfsSortByEnum string

// Set of constants representing the allowable values for ListOccmDemandSignalNotificationConfsSortByEnum
const (
	ListOccmDemandSignalNotificationConfsSortByTimecreated ListOccmDemandSignalNotificationConfsSortByEnum = "timeCreated"
	ListOccmDemandSignalNotificationConfsSortByTimeupdated ListOccmDemandSignalNotificationConfsSortByEnum = "timeUpdated"
)

var mappingListOccmDemandSignalNotificationConfsSortByEnum = map[string]ListOccmDemandSignalNotificationConfsSortByEnum{
	"timeCreated": ListOccmDemandSignalNotificationConfsSortByTimecreated,
	"timeUpdated": ListOccmDemandSignalNotificationConfsSortByTimeupdated,
}

var mappingListOccmDemandSignalNotificationConfsSortByEnumLowerCase = map[string]ListOccmDemandSignalNotificationConfsSortByEnum{
	"timecreated": ListOccmDemandSignalNotificationConfsSortByTimecreated,
	"timeupdated": ListOccmDemandSignalNotificationConfsSortByTimeupdated,
}

// GetListOccmDemandSignalNotificationConfsSortByEnumValues Enumerates the set of values for ListOccmDemandSignalNotificationConfsSortByEnum
func GetListOccmDemandSignalNotificationConfsSortByEnumValues() []ListOccmDemandSignalNotificationConfsSortByEnum {
	values := make([]ListOccmDemandSignalNotificationConfsSortByEnum, 0)
	for _, v := range mappingListOccmDemandSignalNotificationConfsSortByEnum {
		values = append(values, v)
	}
	return values
}

// GetListOccmDemandSignalNotificationConfsSortByEnumStringValues Enumerates the set of values in String for ListOccmDemandSignalNotificationConfsSortByEnum
func GetListOccmDemandSignalNotificationConfsSortByEnumStringValues() []string {
	return []string{
		"timeCreated",
		"timeUpdated",
	}
}

// GetMappingListOccmDemandSignalNotificationConfsSortByEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingListOccmDemandSignalNotificationConfsSortByEnum(val string) (ListOccmDemandSignalNotificationConfsSortByEnum, bool) {
	enum, ok := mappingListOccmDemandSignalNotificationConfsSortByEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
