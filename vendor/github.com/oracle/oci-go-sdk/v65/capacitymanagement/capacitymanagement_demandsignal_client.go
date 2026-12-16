// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// OCI Control Center Capacity Management API
//
// OCI Control Center (OCC) Capacity Management enables you to manage capacity requests in realms where OCI Control Center Capacity Management is available. For more information, see OCI Control Center (https://docs.oracle.com/iaas/Content/control-center/home.htm).
//

package capacitymanagement

import (
	"context"
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/oci-go-sdk/v65/common/auth"
	"net/http"
)

// DemandSignalClient a client for DemandSignal
type DemandSignalClient struct {
	common.BaseClient
	config *common.ConfigurationProvider
}

// NewDemandSignalClientWithConfigurationProvider Creates a new default DemandSignal client with the given configuration provider.
// the configuration provider will be used for the default signer as well as reading the region
func NewDemandSignalClientWithConfigurationProvider(configProvider common.ConfigurationProvider) (client DemandSignalClient, err error) {
	if enabled := common.CheckForEnabledServices("capacitymanagement"); !enabled {
		return client, fmt.Errorf("the Developer Tool configuration disabled this service, this behavior is controlled by OciSdkEnabledServicesMap variables. Please check if your local developer-tool-configuration.json file configured the service you're targeting or contact the cloud provider on the availability of this service")
	}
	provider, err := auth.GetGenericConfigurationProvider(configProvider)
	if err != nil {
		return client, err
	}
	baseClient, e := common.NewClientWithConfig(provider)
	if e != nil {
		return client, e
	}
	return newDemandSignalClientFromBaseClient(baseClient, provider)
}

// NewDemandSignalClientWithOboToken Creates a new default DemandSignal client with the given configuration provider.
// The obotoken will be added to default headers and signed; the configuration provider will be used for the signer
//
//	as well as reading the region
func NewDemandSignalClientWithOboToken(configProvider common.ConfigurationProvider, oboToken string) (client DemandSignalClient, err error) {
	baseClient, err := common.NewClientWithOboToken(configProvider, oboToken)
	if err != nil {
		return client, err
	}

	return newDemandSignalClientFromBaseClient(baseClient, configProvider)
}

func newDemandSignalClientFromBaseClient(baseClient common.BaseClient, configProvider common.ConfigurationProvider) (client DemandSignalClient, err error) {
	// DemandSignal service default circuit breaker is enabled
	baseClient.Configuration.CircuitBreaker = common.NewCircuitBreaker(common.DefaultCircuitBreakerSettingWithServiceName("DemandSignal"))
	common.ConfigCircuitBreakerFromEnvVar(&baseClient)
	common.ConfigCircuitBreakerFromGlobalVar(&baseClient)

	client = DemandSignalClient{BaseClient: baseClient}
	client.BasePath = "20231107"
	err = client.setConfigurationProvider(configProvider)
	return
}

// SetRegion overrides the region of this client.
func (client *DemandSignalClient) SetRegion(region string) {
	client.Host, _ = common.StringToRegion(region).EndpointForTemplateDottedRegion("capacitymanagement", "https://control-center-cp.{region}.oci.{secondLevelDomain}", "control-center-cp")
}

// SetConfigurationProvider sets the configuration provider including the region, returns an error if is not valid
func (client *DemandSignalClient) setConfigurationProvider(configProvider common.ConfigurationProvider) error {
	if ok, err := common.IsConfigurationProviderValid(configProvider); !ok {
		return err
	}

	// Error has been checked already
	region, _ := configProvider.Region()
	client.SetRegion(region)
	if client.Host == "" {
		return fmt.Errorf("invalid region or Host. Endpoint cannot be constructed without endpointServiceName or serviceEndpointTemplate for a dotted region")
	}
	client.config = &configProvider
	return nil
}

// ConfigurationProvider the ConfigurationProvider used in this client, or null if none set
func (client *DemandSignalClient) ConfigurationProvider() *common.ConfigurationProvider {
	return client.config
}

// BulkCreateOccmDemandSignalItem This API will help in bulk creation of demand signal items. This API is atomic i.e either all the demand signal item resources will be created or none will be created.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/BulkCreateOccmDemandSignalItem.go.html to see an example of how to use BulkCreateOccmDemandSignalItem API.
// A default retry strategy applies to this operation BulkCreateOccmDemandSignalItem()
func (client DemandSignalClient) BulkCreateOccmDemandSignalItem(ctx context.Context, request BulkCreateOccmDemandSignalItemRequest) (response BulkCreateOccmDemandSignalItemResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}

	if !(request.OpcRetryToken != nil && *request.OpcRetryToken != "") {
		request.OpcRetryToken = common.String(common.RetryToken())
	}

	ociResponse, err = common.Retry(ctx, request, client.bulkCreateOccmDemandSignalItem, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = BulkCreateOccmDemandSignalItemResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = BulkCreateOccmDemandSignalItemResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(BulkCreateOccmDemandSignalItemResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into BulkCreateOccmDemandSignalItemResponse")
	}
	return
}

// bulkCreateOccmDemandSignalItem implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) bulkCreateOccmDemandSignalItem(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodPost, "/occmDemandSignalItems/actions/bulkCreateDemandSignalItems", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response BulkCreateOccmDemandSignalItemResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "BulkCreateOccmDemandSignalItem")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalItem/BulkCreateOccmDemandSignalItem"
		err = common.PostProcessServiceError(err, "DemandSignal", "BulkCreateOccmDemandSignalItem", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// CreateOccmDemandSignal This is a post API to create occm demand signal.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/CreateOccmDemandSignal.go.html to see an example of how to use CreateOccmDemandSignal API.
// A default retry strategy applies to this operation CreateOccmDemandSignal()
func (client DemandSignalClient) CreateOccmDemandSignal(ctx context.Context, request CreateOccmDemandSignalRequest) (response CreateOccmDemandSignalResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}

	if !(request.OpcRetryToken != nil && *request.OpcRetryToken != "") {
		request.OpcRetryToken = common.String(common.RetryToken())
	}

	ociResponse, err = common.Retry(ctx, request, client.createOccmDemandSignal, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = CreateOccmDemandSignalResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = CreateOccmDemandSignalResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(CreateOccmDemandSignalResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into CreateOccmDemandSignalResponse")
	}
	return
}

// createOccmDemandSignal implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) createOccmDemandSignal(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodPost, "/occmDemandSignals", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response CreateOccmDemandSignalResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "CreateOccmDemandSignal")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignal/CreateOccmDemandSignal"
		err = common.PostProcessServiceError(err, "DemandSignal", "CreateOccmDemandSignal", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// CreateOccmDemandSignalItem This API will create a demand signal item representing a resource request. This needs to be grouped under a demand signal.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/CreateOccmDemandSignalItem.go.html to see an example of how to use CreateOccmDemandSignalItem API.
// A default retry strategy applies to this operation CreateOccmDemandSignalItem()
func (client DemandSignalClient) CreateOccmDemandSignalItem(ctx context.Context, request CreateOccmDemandSignalItemRequest) (response CreateOccmDemandSignalItemResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}

	if !(request.OpcRetryToken != nil && *request.OpcRetryToken != "") {
		request.OpcRetryToken = common.String(common.RetryToken())
	}

	ociResponse, err = common.Retry(ctx, request, client.createOccmDemandSignalItem, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = CreateOccmDemandSignalItemResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = CreateOccmDemandSignalItemResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(CreateOccmDemandSignalItemResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into CreateOccmDemandSignalItemResponse")
	}
	return
}

// createOccmDemandSignalItem implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) createOccmDemandSignalItem(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodPost, "/occmDemandSignalItems", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response CreateOccmDemandSignalItemResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "CreateOccmDemandSignalItem")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalItem/CreateOccmDemandSignalItem"
		err = common.PostProcessServiceError(err, "DemandSignal", "CreateOccmDemandSignalItem", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// CreateOccmDemandSignalNotificationConf This is a post API to create occm demand signal notification configuration.
// compartmentId is the immutable owning compartment or tenancy and is used for authorization.
// topicCompartmentId identifies the destination ONS topic's compartment and does not set ownership.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/CreateOccmDemandSignalNotificationConf.go.html to see an example of how to use CreateOccmDemandSignalNotificationConf API.
// A default retry strategy applies to this operation CreateOccmDemandSignalNotificationConf()
func (client DemandSignalClient) CreateOccmDemandSignalNotificationConf(ctx context.Context, request CreateOccmDemandSignalNotificationConfRequest) (response CreateOccmDemandSignalNotificationConfResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}

	if !(request.OpcRetryToken != nil && *request.OpcRetryToken != "") {
		request.OpcRetryToken = common.String(common.RetryToken())
	}

	ociResponse, err = common.Retry(ctx, request, client.createOccmDemandSignalNotificationConf, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = CreateOccmDemandSignalNotificationConfResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = CreateOccmDemandSignalNotificationConfResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(CreateOccmDemandSignalNotificationConfResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into CreateOccmDemandSignalNotificationConfResponse")
	}
	return
}

// createOccmDemandSignalNotificationConf implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) createOccmDemandSignalNotificationConf(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodPost, "/occmDemandSignalNotificationConfs", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response CreateOccmDemandSignalNotificationConfResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "CreateOccmDemandSignalNotificationConf")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalNotificationConf/CreateOccmDemandSignalNotificationConf"
		err = common.PostProcessServiceError(err, "DemandSignal", "CreateOccmDemandSignalNotificationConf", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// DeleteOccmDemandSignal Marks the latest demand signal version as deleted. The demand signal, its version history,
// demand signal items, and delivery schedules are retained.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/DeleteOccmDemandSignal.go.html to see an example of how to use DeleteOccmDemandSignal API.
// A default retry strategy applies to this operation DeleteOccmDemandSignal()
func (client DemandSignalClient) DeleteOccmDemandSignal(ctx context.Context, request DeleteOccmDemandSignalRequest) (response DeleteOccmDemandSignalResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.deleteOccmDemandSignal, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = DeleteOccmDemandSignalResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = DeleteOccmDemandSignalResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(DeleteOccmDemandSignalResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into DeleteOccmDemandSignalResponse")
	}
	return
}

// deleteOccmDemandSignal implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) deleteOccmDemandSignal(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodDelete, "/occmDemandSignals/{occmDemandSignalId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response DeleteOccmDemandSignalResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "DeleteOccmDemandSignal")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignal/DeleteOccmDemandSignal"
		err = common.PostProcessServiceError(err, "DemandSignal", "DeleteOccmDemandSignal", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// DeleteOccmDemandSignalItem This is a DELETE API which deletes a demand signal item with the provided demand signal item ocid.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/DeleteOccmDemandSignalItem.go.html to see an example of how to use DeleteOccmDemandSignalItem API.
// A default retry strategy applies to this operation DeleteOccmDemandSignalItem()
func (client DemandSignalClient) DeleteOccmDemandSignalItem(ctx context.Context, request DeleteOccmDemandSignalItemRequest) (response DeleteOccmDemandSignalItemResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.deleteOccmDemandSignalItem, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = DeleteOccmDemandSignalItemResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = DeleteOccmDemandSignalItemResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(DeleteOccmDemandSignalItemResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into DeleteOccmDemandSignalItemResponse")
	}
	return
}

// deleteOccmDemandSignalItem implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) deleteOccmDemandSignalItem(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodDelete, "/occmDemandSignalItems/{occmDemandSignalItemId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response DeleteOccmDemandSignalItemResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "DeleteOccmDemandSignalItem")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalItem/DeleteOccmDemandSignalItem"
		err = common.PostProcessServiceError(err, "DemandSignal", "DeleteOccmDemandSignalItem", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// DeleteOccmDemandSignalNotificationConf Marks the demand signal notification configuration as deleted.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/DeleteOccmDemandSignalNotificationConf.go.html to see an example of how to use DeleteOccmDemandSignalNotificationConf API.
// A default retry strategy applies to this operation DeleteOccmDemandSignalNotificationConf()
func (client DemandSignalClient) DeleteOccmDemandSignalNotificationConf(ctx context.Context, request DeleteOccmDemandSignalNotificationConfRequest) (response DeleteOccmDemandSignalNotificationConfResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.deleteOccmDemandSignalNotificationConf, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = DeleteOccmDemandSignalNotificationConfResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = DeleteOccmDemandSignalNotificationConfResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(DeleteOccmDemandSignalNotificationConfResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into DeleteOccmDemandSignalNotificationConfResponse")
	}
	return
}

// deleteOccmDemandSignalNotificationConf implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) deleteOccmDemandSignalNotificationConf(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodDelete, "/occmDemandSignalNotificationConfs/{occmDemandSignalNotificationConfId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response DeleteOccmDemandSignalNotificationConfResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "DeleteOccmDemandSignalNotificationConf")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalNotificationConf/DeleteOccmDemandSignalNotificationConf"
		err = common.PostProcessServiceError(err, "DemandSignal", "DeleteOccmDemandSignalNotificationConf", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// GetOccmCapacityMoveRequest Get a saved capacity movement instruction. Confirmed supplied resources are available through the delivery resource LIST filtered by capacityMoveRequestId. Resolve authorization from saved ownership. A missing or unauthorized resource returns NotAuthorizedOrNotFound.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/GetOccmCapacityMoveRequest.go.html to see an example of how to use GetOccmCapacityMoveRequest API.
// A default retry strategy applies to this operation GetOccmCapacityMoveRequest()
func (client DemandSignalClient) GetOccmCapacityMoveRequest(ctx context.Context, request GetOccmCapacityMoveRequestRequest) (response GetOccmCapacityMoveRequestResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.getOccmCapacityMoveRequest, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = GetOccmCapacityMoveRequestResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = GetOccmCapacityMoveRequestResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(GetOccmCapacityMoveRequestResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into GetOccmCapacityMoveRequestResponse")
	}
	return
}

// getOccmCapacityMoveRequest implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) getOccmCapacityMoveRequest(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmCapacityMoveRequests/{occmCapacityMoveRequestId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response GetOccmCapacityMoveRequestResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "GetOccmCapacityMoveRequest")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmCapacityMoveRequest/GetOccmCapacityMoveRequest"
		err = common.PostProcessServiceError(err, "DemandSignal", "GetOccmCapacityMoveRequest", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// GetOccmCustomerGroupConfig Gets all configuration entries for the customer group associated with the specified compartment.
// Each top-level key in the stored configuration is returned as a separate item.
// This is a read-only configuration endpoint; the configuration has no separate resource OCID.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/GetOccmCustomerGroupConfig.go.html to see an example of how to use GetOccmCustomerGroupConfig API.
// A default retry strategy applies to this operation GetOccmCustomerGroupConfig()
func (client DemandSignalClient) GetOccmCustomerGroupConfig(ctx context.Context, request GetOccmCustomerGroupConfigRequest) (response GetOccmCustomerGroupConfigResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.getOccmCustomerGroupConfig, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = GetOccmCustomerGroupConfigResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = GetOccmCustomerGroupConfigResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(GetOccmCustomerGroupConfigResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into GetOccmCustomerGroupConfigResponse")
	}
	return
}

// getOccmCustomerGroupConfig implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) getOccmCustomerGroupConfig(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmCustomerGroupConfig", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response GetOccmCustomerGroupConfigResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "GetOccmCustomerGroupConfig")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmCustomerGroupConfigCollection/GetOccmCustomerGroupConfig"
		err = common.PostProcessServiceError(err, "DemandSignal", "GetOccmCustomerGroupConfig", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// GetOccmDemandSignal This is a GET API which gets the detailed information about a specific demand signal.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/GetOccmDemandSignal.go.html to see an example of how to use GetOccmDemandSignal API.
// A default retry strategy applies to this operation GetOccmDemandSignal()
func (client DemandSignalClient) GetOccmDemandSignal(ctx context.Context, request GetOccmDemandSignalRequest) (response GetOccmDemandSignalResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.getOccmDemandSignal, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = GetOccmDemandSignalResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = GetOccmDemandSignalResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(GetOccmDemandSignalResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into GetOccmDemandSignalResponse")
	}
	return
}

// getOccmDemandSignal implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) getOccmDemandSignal(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignals/{occmDemandSignalId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response GetOccmDemandSignalResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "GetOccmDemandSignal")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignal/GetOccmDemandSignal"
		err = common.PostProcessServiceError(err, "DemandSignal", "GetOccmDemandSignal", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// GetOccmDemandSignalDeliveryFulfillment Get the fulfillment summary attributed to this delivery schedule. Schedule quantities are informational; customers initiate movement only against an item.
// Require CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_READ. Resolve compartment and customer ownership
// from the saved resource identified by the path parameter, never from caller-supplied ownership claims.
// Allow every existing authorized resource. Missing
// and unauthorized resources receive NotAuthorizedOrNotFound. Existing item and delivery
// API contracts are unchanged. Return every summary property with explicit null for an unknown value,
// never N/A or an invented zero. This GET returns one summary; use the corresponding fulfillment LIST for a paginated collection. No resource history or date breakdown is returned.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/GetOccmDemandSignalDeliveryFulfillment.go.html to see an example of how to use GetOccmDemandSignalDeliveryFulfillment API.
// A default retry strategy applies to this operation GetOccmDemandSignalDeliveryFulfillment()
func (client DemandSignalClient) GetOccmDemandSignalDeliveryFulfillment(ctx context.Context, request GetOccmDemandSignalDeliveryFulfillmentRequest) (response GetOccmDemandSignalDeliveryFulfillmentResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.getOccmDemandSignalDeliveryFulfillment, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = GetOccmDemandSignalDeliveryFulfillmentResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = GetOccmDemandSignalDeliveryFulfillmentResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(GetOccmDemandSignalDeliveryFulfillmentResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into GetOccmDemandSignalDeliveryFulfillmentResponse")
	}
	return
}

// getOccmDemandSignalDeliveryFulfillment implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) getOccmDemandSignalDeliveryFulfillment(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalDeliveryFulfillments/{occmDemandSignalDeliveryId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response GetOccmDemandSignalDeliveryFulfillmentResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "GetOccmDemandSignalDeliveryFulfillment")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalDeliveryFulfillment/GetOccmDemandSignalDeliveryFulfillment"
		err = common.PostProcessServiceError(err, "DemandSignal", "GetOccmDemandSignalDeliveryFulfillment", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// GetOccmDemandSignalItem This is a GET API to get the details of a demand signal item resource representing the details of the resource demanded by you.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/GetOccmDemandSignalItem.go.html to see an example of how to use GetOccmDemandSignalItem API.
// A default retry strategy applies to this operation GetOccmDemandSignalItem()
func (client DemandSignalClient) GetOccmDemandSignalItem(ctx context.Context, request GetOccmDemandSignalItemRequest) (response GetOccmDemandSignalItemResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.getOccmDemandSignalItem, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = GetOccmDemandSignalItemResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = GetOccmDemandSignalItemResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(GetOccmDemandSignalItemResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into GetOccmDemandSignalItemResponse")
	}
	return
}

// getOccmDemandSignalItem implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) getOccmDemandSignalItem(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalItems/{occmDemandSignalItemId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response GetOccmDemandSignalItemResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "GetOccmDemandSignalItem")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalItem/GetOccmDemandSignalItem"
		err = common.PostProcessServiceError(err, "DemandSignal", "GetOccmDemandSignalItem", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// GetOccmDemandSignalItemFulfillment Get the aggregate fulfillment summary for this exact demand signal item version.
// Require CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_READ. Resolve compartment and customer ownership
// from the saved resource identified by the path parameter, never from caller-supplied ownership claims.
// Allow every existing authorized resource. Missing
// and unauthorized resources receive NotAuthorizedOrNotFound. Existing item and delivery
// API contracts are unchanged. Return every summary property with explicit null for an unknown value,
// never N/A or an invented zero. This GET returns one summary; use the corresponding fulfillment LIST for a paginated collection. No resource history or date breakdown is returned.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/GetOccmDemandSignalItemFulfillment.go.html to see an example of how to use GetOccmDemandSignalItemFulfillment API.
// A default retry strategy applies to this operation GetOccmDemandSignalItemFulfillment()
func (client DemandSignalClient) GetOccmDemandSignalItemFulfillment(ctx context.Context, request GetOccmDemandSignalItemFulfillmentRequest) (response GetOccmDemandSignalItemFulfillmentResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.getOccmDemandSignalItemFulfillment, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = GetOccmDemandSignalItemFulfillmentResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = GetOccmDemandSignalItemFulfillmentResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(GetOccmDemandSignalItemFulfillmentResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into GetOccmDemandSignalItemFulfillmentResponse")
	}
	return
}

// getOccmDemandSignalItemFulfillment implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) getOccmDemandSignalItemFulfillment(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalItemFulfillments/{occmDemandSignalItemId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response GetOccmDemandSignalItemFulfillmentResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "GetOccmDemandSignalItemFulfillment")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalItemFulfillment/GetOccmDemandSignalItemFulfillment"
		err = common.PostProcessServiceError(err, "DemandSignal", "GetOccmDemandSignalItemFulfillment", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// GetOccmDemandSignalNotificationConf This is a GET API which gets the detailed information about a specific demand signal notification configuration.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/GetOccmDemandSignalNotificationConf.go.html to see an example of how to use GetOccmDemandSignalNotificationConf API.
// A default retry strategy applies to this operation GetOccmDemandSignalNotificationConf()
func (client DemandSignalClient) GetOccmDemandSignalNotificationConf(ctx context.Context, request GetOccmDemandSignalNotificationConfRequest) (response GetOccmDemandSignalNotificationConfResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.getOccmDemandSignalNotificationConf, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = GetOccmDemandSignalNotificationConfResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = GetOccmDemandSignalNotificationConfResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(GetOccmDemandSignalNotificationConfResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into GetOccmDemandSignalNotificationConfResponse")
	}
	return
}

// getOccmDemandSignalNotificationConf implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) getOccmDemandSignalNotificationConf(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalNotificationConfs/{occmDemandSignalNotificationConfId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response GetOccmDemandSignalNotificationConfResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "GetOccmDemandSignalNotificationConf")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalNotificationConf/GetOccmDemandSignalNotificationConf"
		err = common.PostProcessServiceError(err, "DemandSignal", "GetOccmDemandSignalNotificationConf", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// ListOccmCapacityMoveRequests List saved capacity movement instructions and their current progress. Supply compartmentId for collection
// listing, or capacityMoveRequestId for an exact single-request lookup without requiring compartmentId.
// Omitting both parameters returns MissingParameter. Other filters do not replace this scope requirement.
// For collection listing, authorize CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_INSPECT against the requested
// compartment. For an ID-only lookup, resolve the persisted owning compartment internally and authorize the
// same INSPECT permission there; this ownership lookup does not require the caller's DELIVERY_READ permission.
// Return only the inspect-safe summary collection, not the full GET representation.
// All supplied filters apply together against persisted customer ownership and saved demand/item relationships.
// When compartmentId is supplied, a request from another compartment does not match. Query filters never grant
// access. Unauthorized scopes receive NotAuthorizedOrNotFound. For ID-only
// lookup, a missing request or unresolvable saved owner also returns NotAuthorizedOrNotFound. Within an authorized
// scope, no matching request returns 200 with an empty items array.
// Apply exact capacityMoveRequestId filtering before pagination, so the first page contains at most one summary
// and has no opc-next-page token. Page tokens bind the complete filter set, including capacityMoveRequestId,
// compartment scope and sort order; reject reuse with changed filters. Page tokens do not reserve capacity.
// Each entry represents one movement request with request-wide quantities, even when the request is fulfilled
// across multiple delivery schedules.
// Timestamp ranges are optional and inclusive. Supply complete RFC 3339 timestamps with a timezone;
// date-only values are invalid. Either bound may be omitted; equal bounds are valid. Invalid timestamps
// or a From bound after To return 400. Compare full instants, including offsets and fractional seconds.
// Apply all filters before pagination and bind each supplied bound to continuation tokens. Unknown values
// do not match an explicit bound; omitting a range preserves the existing view and does not set a default window.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmCapacityMoveRequests.go.html to see an example of how to use ListOccmCapacityMoveRequests API.
// A default retry strategy applies to this operation ListOccmCapacityMoveRequests()
func (client DemandSignalClient) ListOccmCapacityMoveRequests(ctx context.Context, request ListOccmCapacityMoveRequestsRequest) (response ListOccmCapacityMoveRequestsResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.listOccmCapacityMoveRequests, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = ListOccmCapacityMoveRequestsResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = ListOccmCapacityMoveRequestsResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(ListOccmCapacityMoveRequestsResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into ListOccmCapacityMoveRequestsResponse")
	}
	return
}

// listOccmCapacityMoveRequests implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) listOccmCapacityMoveRequests(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmCapacityMoveRequests", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response ListOccmCapacityMoveRequestsResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "ListOccmCapacityMoveRequests")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmCapacityMoveRequestCollection/ListOccmCapacityMoveRequests"
		err = common.PostProcessServiceError(err, "DemandSignal", "ListOccmCapacityMoveRequests", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// ListOccmDemandSignalCatalogResources This API will list all the  resources across all demand signal catalogs for a given namespace and customer group containing the caller compartment.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalCatalogResources.go.html to see an example of how to use ListOccmDemandSignalCatalogResources API.
// A default retry strategy applies to this operation ListOccmDemandSignalCatalogResources()
func (client DemandSignalClient) ListOccmDemandSignalCatalogResources(ctx context.Context, request ListOccmDemandSignalCatalogResourcesRequest) (response ListOccmDemandSignalCatalogResourcesResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.listOccmDemandSignalCatalogResources, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = ListOccmDemandSignalCatalogResourcesResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = ListOccmDemandSignalCatalogResourcesResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(ListOccmDemandSignalCatalogResourcesResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into ListOccmDemandSignalCatalogResourcesResponse")
	}
	return
}

// listOccmDemandSignalCatalogResources implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) listOccmDemandSignalCatalogResources(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalCatalogResources", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response ListOccmDemandSignalCatalogResourcesResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "ListOccmDemandSignalCatalogResources")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalCatalogResource/ListOccmDemandSignalCatalogResources"
		err = common.PostProcessServiceError(err, "DemandSignal", "ListOccmDemandSignalCatalogResources", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// ListOccmDemandSignalDeliveries This GET call is used to list all demand signals delivery resources within the compartment passed as a query param.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalDeliveries.go.html to see an example of how to use ListOccmDemandSignalDeliveries API.
// A default retry strategy applies to this operation ListOccmDemandSignalDeliveries()
func (client DemandSignalClient) ListOccmDemandSignalDeliveries(ctx context.Context, request ListOccmDemandSignalDeliveriesRequest) (response ListOccmDemandSignalDeliveriesResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.listOccmDemandSignalDeliveries, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = ListOccmDemandSignalDeliveriesResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = ListOccmDemandSignalDeliveriesResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(ListOccmDemandSignalDeliveriesResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into ListOccmDemandSignalDeliveriesResponse")
	}
	return
}

// listOccmDemandSignalDeliveries implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) listOccmDemandSignalDeliveries(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalDeliveries", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response ListOccmDemandSignalDeliveriesResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "ListOccmDemandSignalDeliveries")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalDeliveryCollection/ListOccmDemandSignalDeliveries"
		err = common.PostProcessServiceError(err, "DemandSignal", "ListOccmDemandSignalDeliveries", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// ListOccmDemandSignalDeliveryFulfillments List one coherent current fulfillment summary per matching delivery. Supply compartmentId for
// collection listing, or occmDemandSignalDeliveryId for an exact lookup without requiring compartmentId.
// Omitting both returns MissingParameter; other filters do not replace this scope requirement.
// For an ID-only lookup, resolve the persisted owning compartment internally and authorize
// CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_INSPECT there. This ownership lookup does not require
// the caller's DELIVERY_READ permission and returns only an inspect-safe summary collection.
// With no demand, item or delivery ID filter, include only resources from the latest demand signal versions.
// Each supplied ID selects that exact saved version, including historical versions; never substitute an ID
// from a newer version. All filters intersect the saved compartment, customer ownership and relationships.
// Mismatched relationships do not match. An item filter selects all that item's deliveries; an exact delivery filter returns at most one row.
// Require CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_INSPECT.
// Unauthorized scopes receive NotAuthorizedOrNotFound. An ID-only
// lookup for a missing resource or unresolvable saved owner also returns NotAuthorizedOrNotFound.
// When compartmentId is supplied, a resource from another compartment does not match.
// Filters never grant access; an authorized scope with no matches returns 200 with an empty items array.
// An exact delivery filter is applied before pagination and returns at most one summary without
// an opc-next-page token. Continuation tokens bind the complete filter set, scope and sorting; reject
// reuse with changed filters. Default to descending selected resource OCID order (demandSignalItemId for items,
// demandSignalDeliveryId for deliveries). Each row
// is coherent, but pages are not a frozen historical snapshot. Unknown status matches no explicit status
// filter; omitting the filter includes it. Return unknown optional facts as JSON null and known empty
// systemTags as {}. Quantities, attribution and status follow the corresponding exact-version GET.
// Delivery quantities are informational; customers request movement only against an item.
// For resource-ID sorting, each request examines at most 1000 candidates after the cursor
// and stops when the requested limit is reached. A filtered ID-sorted page may contain fewer
// results, including zero, and still include opc-next-page. Continue until that header is absent.
// Quantity sorting calculates and sorts the complete matching result on every request, then
// applies offset pagination. Unknown quantities sort last in both directions; equal quantities
// use resource OCID ascending. This can increase latency for large collections. Pages reflect
// current data rather than a frozen snapshot, so changing quantities may shift rows between pages.
// Tokens bind the filters, sort field and direction; ID and quantity cursors are not interchangeable.
// Optional ociCommittedDateFrom and ociCommittedDateTo select an inclusive YYYY-MM-DD range
// against the latest saved commitment date; timestamps use their UTC calendar date. Either
// bound may be supplied alone. Reject invalid dates or a from bound after the to bound.
// Item lists match if any nondeleted delivery falls within the complete range, without
// narrowing the item's returned quantities. Delivery lists match the selected delivery only.
// Missing or invalid saved dates do not match an active date filter. Date bounds also bind
// continuation tokens and intersect all existing filters.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalDeliveryFulfillments.go.html to see an example of how to use ListOccmDemandSignalDeliveryFulfillments API.
// A default retry strategy applies to this operation ListOccmDemandSignalDeliveryFulfillments()
func (client DemandSignalClient) ListOccmDemandSignalDeliveryFulfillments(ctx context.Context, request ListOccmDemandSignalDeliveryFulfillmentsRequest) (response ListOccmDemandSignalDeliveryFulfillmentsResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.listOccmDemandSignalDeliveryFulfillments, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = ListOccmDemandSignalDeliveryFulfillmentsResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = ListOccmDemandSignalDeliveryFulfillmentsResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(ListOccmDemandSignalDeliveryFulfillmentsResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into ListOccmDemandSignalDeliveryFulfillmentsResponse")
	}
	return
}

// listOccmDemandSignalDeliveryFulfillments implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) listOccmDemandSignalDeliveryFulfillments(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalDeliveryFulfillments", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response ListOccmDemandSignalDeliveryFulfillmentsResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "ListOccmDemandSignalDeliveryFulfillments")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalDeliveryFulfillmentCollection/ListOccmDemandSignalDeliveryFulfillments"
		err = common.PostProcessServiceError(err, "DemandSignal", "ListOccmDemandSignalDeliveryFulfillments", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// ListOccmDemandSignalDeliveryHoldingAvailabilities List physical holding entries with positive holdingQuantity, including expired entries that still
// contain capacity. Pending and requestable balances are provided by fulfillment; customers request
// movement against an item, not a holding entry.
// Read current allocation quantity, physical arrival, source location, reported update time and stored
// expiry from OCCM_PARTNER_ALLOCATION. Read commitment from the associated saved Kiev delivery
// timeDelivered. Derive expiryIntervalInDays as complete elapsed days between the later of arrival
// and commitment and the stored expiry, discarding partial days; missing inputs produce null.
// Return stored expiry directly without applying a 30/45-day formula.
// compartmentId is required. With no item or delivery filter, return all matching entries in that
// compartment. An item filter includes entries across that item's deliveries; a delivery filter
// selects entries for that delivery. Supplied demand, item and delivery filters all apply together
// to the saved relationships and never grant access. Require CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_INSPECT
// and enforce saved customer ownership and server-controlled feature entitlement. Never-enabled
// customer groups receive NotAuthorizedOrNotFound.
// All scopes use the same paginated response. Bind continuation tokens to the authorized scope,
// filters and sort order; tokens do not reserve capacity. Default to timeExpires ASC (earliest expiration first), with
// unknown sort values last and an internal stable tie-breaker. Return unknown optional facts as JSON null.
// Timestamp ranges are optional and inclusive. Supply complete RFC 3339 timestamps with a timezone;
// date-only values are invalid. Either bound may be omitted; equal bounds are valid. Invalid timestamps
// or a From bound after To return 400. Compare full instants, including offsets and fractional seconds.
// Apply all filters before pagination and bind each supplied bound to continuation tokens. Missing physical availability returns 500; unknown optional expiry does not match an explicit bound; omitting a range preserves the existing view and does not set a default window.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalDeliveryHoldingAvailabilities.go.html to see an example of how to use ListOccmDemandSignalDeliveryHoldingAvailabilities API.
// A default retry strategy applies to this operation ListOccmDemandSignalDeliveryHoldingAvailabilities()
func (client DemandSignalClient) ListOccmDemandSignalDeliveryHoldingAvailabilities(ctx context.Context, request ListOccmDemandSignalDeliveryHoldingAvailabilitiesRequest) (response ListOccmDemandSignalDeliveryHoldingAvailabilitiesResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.listOccmDemandSignalDeliveryHoldingAvailabilities, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = ListOccmDemandSignalDeliveryHoldingAvailabilitiesResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = ListOccmDemandSignalDeliveryHoldingAvailabilitiesResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(ListOccmDemandSignalDeliveryHoldingAvailabilitiesResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into ListOccmDemandSignalDeliveryHoldingAvailabilitiesResponse")
	}
	return
}

// listOccmDemandSignalDeliveryHoldingAvailabilities implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) listOccmDemandSignalDeliveryHoldingAvailabilities(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalDeliveryHoldingAvailabilities", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response ListOccmDemandSignalDeliveryHoldingAvailabilitiesResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "ListOccmDemandSignalDeliveryHoldingAvailabilities")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalDeliveryHoldingAvailabilityCollection/ListOccmDemandSignalDeliveryHoldingAvailabilities"
		err = common.PostProcessServiceError(err, "DemandSignal", "ListOccmDemandSignalDeliveryHoldingAvailabilities", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// ListOccmDemandSignalDeliveryResources List one historical entry per resource in each confirmed supply event. Resource IDs may repeat across events. Resource-specific details are returned in
// resourceProperties; its keys vary by resource type and are not filterable. Returned resource and location
// details are inspect-safe customer summaries. Filter by demand signal, item, delivery, movement request, region or availability
// domain; all supplied filters apply together against saved ownership and attribution. Results are restricted to
// persisted customer ownership. Query filters never grant access. Never-enabled customer groups receive
// NotAuthorizedOrNotFound. Page tokens bind the query scope and sort order and do not reserve capacity.
// Sort by actual timeSupplied, defaulting to DESC; equal values use a stable internal record tie-breaker.
// Timestamp ranges are optional and inclusive. Supply complete RFC 3339 timestamps with a timezone;
// date-only values are invalid. Either bound may be omitted; equal bounds are valid. Invalid timestamps
// or a From bound after To return 400. Compare full instants, including offsets and fractional seconds.
// Apply all filters before pagination and bind each supplied bound to continuation tokens. Missing saved supply times return 500; omitting a range preserves the existing view and does not set a default window.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalDeliveryResources.go.html to see an example of how to use ListOccmDemandSignalDeliveryResources API.
// A default retry strategy applies to this operation ListOccmDemandSignalDeliveryResources()
func (client DemandSignalClient) ListOccmDemandSignalDeliveryResources(ctx context.Context, request ListOccmDemandSignalDeliveryResourcesRequest) (response ListOccmDemandSignalDeliveryResourcesResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.listOccmDemandSignalDeliveryResources, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = ListOccmDemandSignalDeliveryResourcesResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = ListOccmDemandSignalDeliveryResourcesResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(ListOccmDemandSignalDeliveryResourcesResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into ListOccmDemandSignalDeliveryResourcesResponse")
	}
	return
}

// listOccmDemandSignalDeliveryResources implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) listOccmDemandSignalDeliveryResources(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalDeliveryResources", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response ListOccmDemandSignalDeliveryResourcesResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "ListOccmDemandSignalDeliveryResources")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalDeliveryResourceCollection/ListOccmDemandSignalDeliveryResources"
		err = common.PostProcessServiceError(err, "DemandSignal", "ListOccmDemandSignalDeliveryResources", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// ListOccmDemandSignalItemFulfillments List one coherent current fulfillment summary per matching item. Supply compartmentId for
// collection listing, or occmDemandSignalItemId for an exact lookup without requiring compartmentId.
// Omitting both returns MissingParameter; other filters do not replace this scope requirement.
// For an ID-only lookup, resolve the persisted owning compartment internally and authorize
// CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_INSPECT there. This ownership lookup does not require
// the caller's DELIVERY_READ permission and returns only an inspect-safe summary collection.
// With no demand, item or delivery ID filter, include only resources from the latest demand signal versions.
// Each supplied ID selects that exact saved version, including historical versions; never substitute an ID
// from a newer version. All filters intersect the saved compartment, customer ownership and relationships.
// Mismatched relationships do not match. An exact item filter returns at most one row.
// Require CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_INSPECT.
// Unauthorized scopes receive NotAuthorizedOrNotFound. An ID-only
// lookup for a missing resource or unresolvable saved owner also returns NotAuthorizedOrNotFound.
// When compartmentId is supplied, a resource from another compartment does not match.
// Filters never grant access; an authorized scope with no matches returns 200 with an empty items array.
// An exact item filter is applied before pagination and returns at most one summary without
// an opc-next-page token. Continuation tokens bind the complete filter set, scope and sorting; reject
// reuse with changed filters. Default to descending selected resource OCID order (demandSignalItemId for items,
// demandSignalDeliveryId for deliveries). Each row
// is coherent, but pages are not a frozen historical snapshot. Unknown status matches no explicit status
// filter; omitting the filter includes it. Return unknown optional facts as JSON null and known empty
// systemTags as {}. Quantities, attribution and status follow the corresponding exact-version GET.
// Delivery quantities are informational; customers request movement only against an item.
// For resource-ID sorting, each request examines at most 1000 candidates after the cursor
// and stops when the requested limit is reached. A filtered ID-sorted page may contain fewer
// results, including zero, and still include opc-next-page. Continue until that header is absent.
// Quantity sorting calculates and sorts the complete matching result on every request, then
// applies offset pagination. Unknown quantities sort last in both directions; equal quantities
// use resource OCID ascending. This can increase latency for large collections. Pages reflect
// current data rather than a frozen snapshot, so changing quantities may shift rows between pages.
// Tokens bind the filters, sort field and direction; ID and quantity cursors are not interchangeable.
// Optional ociCommittedDateFrom and ociCommittedDateTo select an inclusive YYYY-MM-DD range
// against the latest saved commitment date; timestamps use their UTC calendar date. Either
// bound may be supplied alone. Reject invalid dates or a from bound after the to bound.
// Item lists match if any nondeleted delivery falls within the complete range, without
// narrowing the item's returned quantities. Delivery lists match the selected delivery only.
// Missing or invalid saved dates do not match an active date filter. Date bounds also bind
// continuation tokens and intersect all existing filters.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalItemFulfillments.go.html to see an example of how to use ListOccmDemandSignalItemFulfillments API.
// A default retry strategy applies to this operation ListOccmDemandSignalItemFulfillments()
func (client DemandSignalClient) ListOccmDemandSignalItemFulfillments(ctx context.Context, request ListOccmDemandSignalItemFulfillmentsRequest) (response ListOccmDemandSignalItemFulfillmentsResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.listOccmDemandSignalItemFulfillments, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = ListOccmDemandSignalItemFulfillmentsResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = ListOccmDemandSignalItemFulfillmentsResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(ListOccmDemandSignalItemFulfillmentsResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into ListOccmDemandSignalItemFulfillmentsResponse")
	}
	return
}

// listOccmDemandSignalItemFulfillments implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) listOccmDemandSignalItemFulfillments(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalItemFulfillments", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response ListOccmDemandSignalItemFulfillmentsResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "ListOccmDemandSignalItemFulfillments")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalItemFulfillmentCollection/ListOccmDemandSignalItemFulfillments"
		err = common.PostProcessServiceError(err, "DemandSignal", "ListOccmDemandSignalItemFulfillments", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// ListOccmDemandSignalItems This API will list the detailed information about the resources demanded as part of the demand signal.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalItems.go.html to see an example of how to use ListOccmDemandSignalItems API.
// A default retry strategy applies to this operation ListOccmDemandSignalItems()
func (client DemandSignalClient) ListOccmDemandSignalItems(ctx context.Context, request ListOccmDemandSignalItemsRequest) (response ListOccmDemandSignalItemsResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.listOccmDemandSignalItems, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = ListOccmDemandSignalItemsResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = ListOccmDemandSignalItemsResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(ListOccmDemandSignalItemsResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into ListOccmDemandSignalItemsResponse")
	}
	return
}

// listOccmDemandSignalItems implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) listOccmDemandSignalItems(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalItems", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response ListOccmDemandSignalItemsResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "ListOccmDemandSignalItems")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalItem/ListOccmDemandSignalItems"
		err = common.PostProcessServiceError(err, "DemandSignal", "ListOccmDemandSignalItems", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// ListOccmDemandSignalNotificationConfs Lists notification configurations in the required owning compartment or tenancy, compartmentId.
// Authorize INSPECT against compartmentId and return only configurations with that saved ownership.
// Other filters, including topicId, intersect with this scope and do not grant access.
// topicCompartmentId is the destination topic's compartment, not the configuration's ownership scope.
// Configurations have no user-assigned name or displayName, so name-based filtering is not exposed.
// Use the topicId filter to select configurations within the required owning compartment.
// notificationType describes the events the configuration publishes.
// Apply filters before pagination and bind continuation tokens to compartmentId and all supplied filters.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignalNotificationConfs.go.html to see an example of how to use ListOccmDemandSignalNotificationConfs API.
// A default retry strategy applies to this operation ListOccmDemandSignalNotificationConfs()
func (client DemandSignalClient) ListOccmDemandSignalNotificationConfs(ctx context.Context, request ListOccmDemandSignalNotificationConfsRequest) (response ListOccmDemandSignalNotificationConfsResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.listOccmDemandSignalNotificationConfs, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = ListOccmDemandSignalNotificationConfsResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = ListOccmDemandSignalNotificationConfsResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(ListOccmDemandSignalNotificationConfsResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into ListOccmDemandSignalNotificationConfsResponse")
	}
	return
}

// listOccmDemandSignalNotificationConfs implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) listOccmDemandSignalNotificationConfs(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignalNotificationConfs", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response ListOccmDemandSignalNotificationConfsResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "ListOccmDemandSignalNotificationConfs")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalNotificationConf/ListOccmDemandSignalNotificationConfs"
		err = common.PostProcessServiceError(err, "DemandSignal", "ListOccmDemandSignalNotificationConfs", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// ListOccmDemandSignals This GET call is used to list all demand signals within the compartment passed as a query parameter.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/ListOccmDemandSignals.go.html to see an example of how to use ListOccmDemandSignals API.
// A default retry strategy applies to this operation ListOccmDemandSignals()
func (client DemandSignalClient) ListOccmDemandSignals(ctx context.Context, request ListOccmDemandSignalsRequest) (response ListOccmDemandSignalsResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.listOccmDemandSignals, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = ListOccmDemandSignalsResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = ListOccmDemandSignalsResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(ListOccmDemandSignalsResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into ListOccmDemandSignalsResponse")
	}
	return
}

// listOccmDemandSignals implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) listOccmDemandSignals(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodGet, "/occmDemandSignals", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response ListOccmDemandSignalsResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "ListOccmDemandSignals")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignal/ListOccmDemandSignals"
		err = common.PostProcessServiceError(err, "DemandSignal", "ListOccmDemandSignals", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// RequestOccmCapacityMove Synchronously create a durable movement instruction for a positive quantity against one existing demand signal item. Atomically persist the immutable instruction, protected claim and recoverable dispatch intent before returning 201. Reconstruct the original creation response from immutable saved facts for equivalent retries. The instruction is fully created and immediately readable through GetOccmCapacityMoveRequest when the response is returned. Return its complete resource representation and absolute resource URI in Location and Content-Location. Creation does not wait for partner acceptance or physical movement, which are subsequent business lifecycle transitions. Use the handover SLA defined in the existing allocation tables. Track business progress using capacityMoveRequestId and the instruction GET API. At admission, recompute the authoritative item-level requestableQuantity using current eligibility, expiry and every saved outstanding claim, including claims awaiting CCMS attribution. Check requestedQuantity against that value and protect it in the same transaction as instruction creation. Raw holdingQuantity totals and only the known delivery requestable totals are not admission limits. Reject excessive requests in full without creating a request or clipping quantity. Saving the claim immediately contributes to the item's pendingSupplyQuantity and reduces its requestableQuantity, before partner acceptance. Other unclaimed item capacity remains requestable. Same-token equivalent retries return the original 201 response, resource representation, resource URI, ETag, ID and creation time; changed instructions conflict. Echo the current opc-request-id for each attempt. Never release protection on timeout or uncertain outcomes. Persisted ownership and the operation's authorization are required. Return every response field, using JSON null for unknown optional values. The client cannot choose schedules, PORs, destination overrides or dates.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/RequestOccmCapacityMove.go.html to see an example of how to use RequestOccmCapacityMove API.
// A default retry strategy applies to this operation RequestOccmCapacityMove()
func (client DemandSignalClient) RequestOccmCapacityMove(ctx context.Context, request RequestOccmCapacityMoveRequest) (response RequestOccmCapacityMoveResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}

	if !(request.OpcRetryToken != nil && *request.OpcRetryToken != "") {
		request.OpcRetryToken = common.String(common.RetryToken())
	}

	ociResponse, err = common.Retry(ctx, request, client.requestOccmCapacityMove, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = RequestOccmCapacityMoveResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = RequestOccmCapacityMoveResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(RequestOccmCapacityMoveResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into RequestOccmCapacityMoveResponse")
	}
	return
}

// requestOccmCapacityMove implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) requestOccmCapacityMove(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodPost, "/occmDemandSignalItems/{occmDemandSignalItemId}/actions/requestCapacityMove", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response RequestOccmCapacityMoveResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "RequestOccmCapacityMove")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmCapacityMoveRequest/RequestOccmCapacityMove"
		err = common.PostProcessServiceError(err, "DemandSignal", "RequestOccmCapacityMove", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// SendTestNotification Sends a test notification to the destination topic saved in the specified notification configuration.
// Requires CONTROL_CENTER_DEMAND_SIGNAL_NOTIFICATION_CONF_READ in the configuration's saved compartmentId.
// Reads the saved configuration without modifying it; sending a test notification does not require UPDATE permission.
// Resolve ownership internally and check READ against that saved owner.
// Derive the target-tenancyId header from the same saved owner. Request-supplied compartment or topic values
// do not change the authorization scope. A missing configuration or unresolvable owner returns NotAuthorizedOrNotFound.
// Publishing to the configured ONS topic is a downstream service operation, not a cross-tenancy grant to the caller.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/SendTestNotification.go.html to see an example of how to use SendTestNotification API.
// A default retry strategy applies to this operation SendTestNotification()
func (client DemandSignalClient) SendTestNotification(ctx context.Context, request SendTestNotificationRequest) (response SendTestNotificationResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}

	if !(request.OpcRetryToken != nil && *request.OpcRetryToken != "") {
		request.OpcRetryToken = common.String(common.RetryToken())
	}

	ociResponse, err = common.Retry(ctx, request, client.sendTestNotification, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = SendTestNotificationResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = SendTestNotificationResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(SendTestNotificationResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into SendTestNotificationResponse")
	}
	return
}

// sendTestNotification implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) sendTestNotification(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodPost, "/occmDemandSignalNotificationConfs/actions/sendTestNotification", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response SendTestNotificationResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "SendTestNotification")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/TestNotification/SendTestNotification"
		err = common.PostProcessServiceError(err, "DemandSignal", "SendTestNotification", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// UpdateOccmDemandSignal This is a PUT API which shall be used to update the metadata of the demand signal.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/UpdateOccmDemandSignal.go.html to see an example of how to use UpdateOccmDemandSignal API.
// A default retry strategy applies to this operation UpdateOccmDemandSignal()
func (client DemandSignalClient) UpdateOccmDemandSignal(ctx context.Context, request UpdateOccmDemandSignalRequest) (response UpdateOccmDemandSignalResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.updateOccmDemandSignal, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = UpdateOccmDemandSignalResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = UpdateOccmDemandSignalResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(UpdateOccmDemandSignalResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into UpdateOccmDemandSignalResponse")
	}
	return
}

// updateOccmDemandSignal implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) updateOccmDemandSignal(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodPut, "/occmDemandSignals/{occmDemandSignalId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response UpdateOccmDemandSignalResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "UpdateOccmDemandSignal")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignal/UpdateOccmDemandSignal"
		err = common.PostProcessServiceError(err, "DemandSignal", "UpdateOccmDemandSignal", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// UpdateOccmDemandSignalItem This is a PUT API which can be used to update the demand signal item resource.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/UpdateOccmDemandSignalItem.go.html to see an example of how to use UpdateOccmDemandSignalItem API.
// A default retry strategy applies to this operation UpdateOccmDemandSignalItem()
func (client DemandSignalClient) UpdateOccmDemandSignalItem(ctx context.Context, request UpdateOccmDemandSignalItemRequest) (response UpdateOccmDemandSignalItemResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.updateOccmDemandSignalItem, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = UpdateOccmDemandSignalItemResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = UpdateOccmDemandSignalItemResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(UpdateOccmDemandSignalItemResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into UpdateOccmDemandSignalItemResponse")
	}
	return
}

// updateOccmDemandSignalItem implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) updateOccmDemandSignalItem(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodPut, "/occmDemandSignalItems/{occmDemandSignalItemId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response UpdateOccmDemandSignalItemResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "UpdateOccmDemandSignalItem")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalItem/UpdateOccmDemandSignalItem"
		err = common.PostProcessServiceError(err, "DemandSignal", "UpdateOccmDemandSignalItem", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}

// UpdateOccmDemandSignalNotificationConf This is a PUT API which shall be used to update the metadata of the demand signal notification configuration.
// Authorize against the saved compartmentId. The owning compartment or tenancy is immutable.
// Updating the destination topic does not change ownership.
//
// # See also
//
// Click https://docs.oracle.com/en-us/iaas/tools/go-sdk-examples/latest/capacitymanagement/UpdateOccmDemandSignalNotificationConf.go.html to see an example of how to use UpdateOccmDemandSignalNotificationConf API.
// A default retry strategy applies to this operation UpdateOccmDemandSignalNotificationConf()
func (client DemandSignalClient) UpdateOccmDemandSignalNotificationConf(ctx context.Context, request UpdateOccmDemandSignalNotificationConfRequest) (response UpdateOccmDemandSignalNotificationConfResponse, err error) {
	var ociResponse common.OCIResponse
	policy := common.DefaultRetryPolicy()
	if client.RetryPolicy() != nil {
		policy = *client.RetryPolicy()
	}
	if request.RetryPolicy() != nil {
		policy = *request.RetryPolicy()
	}
	ociResponse, err = common.Retry(ctx, request, client.updateOccmDemandSignalNotificationConf, policy)
	if err != nil {
		if ociResponse != nil {
			if httpResponse := ociResponse.HTTPResponse(); httpResponse != nil {
				opcRequestId := httpResponse.Header.Get("opc-request-id")
				response = UpdateOccmDemandSignalNotificationConfResponse{RawResponse: httpResponse, OpcRequestId: &opcRequestId}
			} else {
				response = UpdateOccmDemandSignalNotificationConfResponse{}
			}
		}
		return
	}
	if convertedResponse, ok := ociResponse.(UpdateOccmDemandSignalNotificationConfResponse); ok {
		response = convertedResponse
	} else {
		err = fmt.Errorf("failed to convert OCIResponse into UpdateOccmDemandSignalNotificationConfResponse")
	}
	return
}

// updateOccmDemandSignalNotificationConf implements the OCIOperation interface (enables retrying operations)
func (client DemandSignalClient) updateOccmDemandSignalNotificationConf(ctx context.Context, request common.OCIRequest, binaryReqBody *common.OCIReadSeekCloser, extraHeaders map[string]string) (common.OCIResponse, error) {

	httpRequest, err := request.HTTPRequest(http.MethodPut, "/occmDemandSignalNotificationConfs/{occmDemandSignalNotificationConfId}", binaryReqBody, extraHeaders)
	if err != nil {
		return nil, err
	}

	var response UpdateOccmDemandSignalNotificationConfResponse
	var httpResponse *http.Response
	httpResponse, err = client.CallWithServiceAndOperationName(ctx, &httpRequest, "demandSignal", "UpdateOccmDemandSignalNotificationConf")
	defer common.CloseBodyIfValid(httpResponse)
	response.RawResponse = httpResponse
	if err != nil {
		apiReferenceLink := "https://docs.oracle.com/iaas/api/#/en/occm/20231107/OccmDemandSignalNotificationConf/UpdateOccmDemandSignalNotificationConf"
		err = common.PostProcessServiceError(err, "DemandSignal", "UpdateOccmDemandSignalNotificationConf", apiReferenceLink)
		return response, err
	}

	err = common.UnmarshalResponse(httpResponse, &response)
	return response, err
}
