// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package dif

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_dif "github.com/oracle/oci-go-sdk/v65/dif"
	tf_client "github.com/oracle/terraform-provider-oci/internal/client"
)

func TestDifActionFailuresKeepTriggersRetryable(t *testing.T) {
	for _, action := range []string{"add", "deploy", "retry"} {
		t.Run(action, func(t *testing.T) {
			before := difTestConfiguration("", nil)
			block := "managedkafka"
			payload := map[string]interface{}{"instance_id": "tfkafka", "artifact_object_storage_path": "oci://bucket@namespace/topics.zip"}
			if action == "add" {
				block = "dataintegration"
				payload = map[string]interface{}{"instance_id": "tfdi", "is_private_network_enabled": false}
			}
			if action != "add" {
				before = difTestConfiguration("managedkafka", payload)
			}
			after := difTestConfiguration(block, payload)
			triggers := []string{"deploy_artifacts_trigger"}
			expectedPath := "/actions/deployArtifacts"
			if action == "add" {
				triggers = []string{"add_service_trigger", "deploy_artifacts_trigger"}
				expectedPath = "/actions/addService"
			}
			if action == "retry" {
				triggers = []string{"retry_trigger"}
				expectedPath = "/actions/retry"
			}
			for _, trigger := range triggers {
				after[trigger] = 1
			}
			data, _, err := difTestDiff(t, before, after)
			if err != nil {
				t.Fatal(err)
			}
			called := 0
			sdk := &oci_dif.StackClient{BaseClient: oci_common.BaseClient{
				Host: "https://dif.example.invalid", BasePath: "20250830", UserAgent: "terraform-provider-oci-test", Signer: difTestSigner{},
				HTTPClient: difTestDispatcher(func(request *http.Request) (*http.Response, error) {
					response := &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Request: request}
					body := `{"id":"tfstack","lifecycleState":"ACTIVE","services":["OBJECTSTORAGE"],"stackTemplates":["DATALAKE"],"serviceDetails":[{"instanceId":"base","serviceType":"OBJECTSTORAGE"}]}`
					if request.Method != http.MethodGet {
						called++
						if !strings.HasSuffix(request.URL.Path, expectedPath) {
							t.Fatalf("unexpected mutation: %s", request.URL.Path)
						}
						response.StatusCode = 400
						body = `{"code":"InvalidParameter","message":"injected action failure"}`
					}
					response.Body = io.NopCloser(strings.NewReader(body))
					return response, nil
				}),
			}}
			clients := &tf_client.OracleClients{SdkClientMap: map[string]interface{}{"oci_dif.StackClient": sdk}}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			diagnostics := updateDifStackWithContext(ctx, data, clients)
			if !diagnostics.HasError() {
				t.Fatal("failed action did not return an error")
			}
			if called != 1 {
				t.Fatalf("mutation count=%d, want 1", called)
			}
			for _, trigger := range triggers {
				if got := data.Get(trigger).(int); got != 0 {
					t.Fatalf("%s=%d after failure, want 0", trigger, got)
				}
			}
			diff, err := DifStackResource().Diff(context.Background(), data.State(), terraform.NewResourceConfigRaw(after), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, trigger := range triggers {
				if diff == nil || diff.Attributes[trigger] == nil || diff.Attributes[trigger].New != "1" {
					t.Fatalf("%s cannot be retried from failed state", trigger)
				}
			}
		})
	}
}

func TestDifRetryRecognizesStackWorkRequestEntity(t *testing.T) {
	data, _, err := difTestDiff(t, difTestConfiguration("", nil), difTestConfiguration("", nil))
	if err != nil {
		t.Fatal(err)
	}
	retryCalls, workRequests := 0, 0
	sdk := &oci_dif.StackClient{BaseClient: oci_common.BaseClient{
		Host: "https://dif.example.invalid", BasePath: "20250830", UserAgent: "terraform-provider-oci-test", Signer: difTestSigner{},
		HTTPClient: difTestDispatcher(func(request *http.Request) (*http.Response, error) {
			response := &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Request: request}
			body := `{"id":"tfstack","lifecycleState":"ACTIVE"}`
			switch {
			case strings.HasSuffix(request.URL.Path, "/actions/retry"):
				retryCalls++
				response.StatusCode = 202
				response.Header.Set("opc-work-request-id", "tfworkrequest")
				body = `{}`
			case strings.HasSuffix(request.URL.Path, "/workRequests/tfworkrequest"):
				workRequests++
				body = `{"id":"tfworkrequest","status":"SUCCEEDED","operationType":"UPDATE_STACK","compartmentId":"compartment","percentComplete":100,"timeAccepted":"2026-11-18T00:00:00Z","timeFinished":"2026-11-18T00:00:01Z","resources":[{"entityType":"dataIntelligenceEntity","identifier":"tfstack","actionType":"UPDATED"},{"entityType":"artifactDeployEntity","identifier":"other","actionType":"UPDATED"}]}`
			case strings.HasSuffix(request.URL.Path, "/stacks/tfstack"):
			default:
				t.Fatalf("unexpected request during successful retry: %s", request.URL.Path)
			}
			response.Body = io.NopCloser(strings.NewReader(body))
			return response, nil
		}),
	}}
	crud := &DifStackResourceCrud{Client: sdk}
	crud.D = data
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := crud.RetryStack(ctx); err != nil {
		t.Fatal(err)
	}
	if retryCalls != 1 || workRequests == 0 {
		t.Fatalf("retry calls=%d work-request reads=%d", retryCalls, workRequests)
	}
}
