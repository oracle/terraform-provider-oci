// Copyright (c) 2017, 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package database

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_database "github.com/oracle/oci-go-sdk/v65/database"

	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

type databaseNoopSigner struct{}

func (databaseNoopSigner) Sign(*http.Request) error {
	return nil
}

func TestDatabaseDbSystemGetDbHomeInfoUsesDatabaseCurrentDbHome(t *testing.T) {
	const (
		databaseID    = "D1"
		oldDbHomeID   = "H1"
		currentHomeID = "H2"
	)

	var requestMutex sync.Mutex
	var requestPaths []string
	server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		requestMutex.Lock()
		requestPaths = append(requestPaths, request.URL.Path)
		requestMutex.Unlock()

		responseWriter.Header().Set("Content-Type", "application/json")
		switch request.URL.Path {
		case "/20160918/databases/" + databaseID:
			_ = json.NewEncoder(responseWriter).Encode(map[string]interface{}{
				"id":             databaseID,
				"compartmentId":  "C1",
				"dbName":         "PROD",
				"dbUniqueName":   "PROD_UNIQUE",
				"lifecycleState": "AVAILABLE",
				"dbHomeId":       currentHomeID,
				"dbSystemId":     "S1",
			})
		case "/20160918/dbHomes/" + currentHomeID:
			_ = json.NewEncoder(responseWriter).Encode(map[string]interface{}{
				"id":             currentHomeID,
				"compartmentId":  "C1",
				"displayName":    "current-home",
				"lifecycleState": "AVAILABLE",
				"dbVersion":      "19.24.0.0",
				"dbHomeLocation": "/u01/app/oracle/product/19.0.0/dbhome_2",
				"dbSystemId":     "S1",
			})
		default:
			http.Error(responseWriter, "unexpected request", http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := oci_database.DatabaseClient{BaseClient: oci_common.BaseClient{
		HTTPClient: server.Client(),
		Signer:     databaseNoopSigner{},
		Host:       server.URL,
		BasePath:   "20160918",
		UserAgent:  "terraform-provider-oci-test",
	}}

	resourceData := schema.TestResourceDataRaw(t, DatabaseDbSystemResource().Schema, map[string]interface{}{
		"availability_domain": "AD-1",
		"compartment_id":      "C1",
		"db_home": []interface{}{map[string]interface{}{
			"database": []interface{}{map[string]interface{}{
				"admin_password": "NotARealPassword1!",
				"db_name":        "PROD",
			}},
		}},
		"hostname":        "dbsystem",
		"shape":           "VM.Standard2.1",
		"ssh_public_keys": []interface{}{"ssh-rsa test-key"},
		"subnet_id":       "SUBNET1",
	})
	if err := resourceData.Set("db_home", []interface{}{map[string]interface{}{
		"id":         oldDbHomeID,
		"db_version": "19.18.0.0",
		"database": []interface{}{map[string]interface{}{
			"admin_password": "NotARealPassword1!",
			"db_name":        "PROD",
			"id":             databaseID,
		}},
	}}); err != nil {
		t.Fatalf("failed to seed old DB home state: %v", err)
	}

	crud := &DatabaseDbSystemResourceCrud{
		BaseCrud: tfresource.BaseCrud{D: resourceData},
		Client:   &client,
		Res: &oci_database.DbSystem{
			Id:            oci_common.String("S1"),
			CompartmentId: oci_common.String("C1"),
		},
	}

	if err := crud.getDbHomeInfo(context.Background()); err != nil {
		t.Fatalf("getDbHomeInfo returned an error: %v", err)
	}
	if err := crud.SetData(); err != nil {
		t.Fatalf("SetData returned an error: %v", err)
	}

	requestMutex.Lock()
	gotRequestPaths := append([]string(nil), requestPaths...)
	requestMutex.Unlock()
	wantRequestPaths := []string{
		"/20160918/databases/" + databaseID,
		"/20160918/dbHomes/" + currentHomeID,
	}
	if !reflect.DeepEqual(gotRequestPaths, wantRequestPaths) {
		t.Fatalf("unexpected refresh requests: got %v, want %v", gotRequestPaths, wantRequestPaths)
	}

	if got := resourceData.Get("db_home.0.id"); got != currentHomeID {
		t.Errorf("DB home ID in state = %q, want %q", got, currentHomeID)
	}
	if got := resourceData.Get("db_home.0.db_version"); got != "19.24.0.0" {
		t.Errorf("DB version in state = %q, want %q", got, "19.24.0.0")
	}
	if got := resourceData.Get("db_home.0.database.0.id"); got != databaseID {
		t.Errorf("database ID in state = %q, want unchanged ID %q", got, databaseID)
	}
}

func TestDatabaseDbSystemUpdateComputeCountOnlyWhenChanged(t *testing.T) {
	const dbSystemID = "S1"

	testCases := []struct {
		name              string
		diff              *terraform.InstanceDiff
		wantComputeCount  *int
		wantDataStorageGB *int
	}{
		{
			name: "storage-only update omits unchanged compute_count",
			diff: &terraform.InstanceDiff{
				Attributes: map[string]*terraform.ResourceAttrDiff{
					"data_storage_size_in_gb": {
						Old: "256",
						New: "512",
					},
				},
			},
			wantComputeCount:  nil,
			wantDataStorageGB: oci_common.Int(512),
		},
		{
			name: "compute_count update sends new compute_count",
			diff: &terraform.InstanceDiff{
				Attributes: map[string]*terraform.ResourceAttrDiff{
					"compute_count": {
						Old: "4",
						New: "8",
					},
				},
			},
			wantComputeCount:  oci_common.Int(8),
			wantDataStorageGB: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var (
				mu             sync.Mutex
				updateBody     map[string]interface{}
				updateReceived bool
			)

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodPut && r.URL.Path == "/20160918/dbSystems/"+dbSystemID:
					var body map[string]interface{}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
					mu.Lock()
					updateBody = body
					updateReceived = true
					mu.Unlock()

					respComputeCount := 4
					if tc.wantComputeCount != nil {
						respComputeCount = *tc.wantComputeCount
					}
					respStorage := 256
					if tc.wantDataStorageGB != nil {
						respStorage = *tc.wantDataStorageGB
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"id":                   dbSystemID,
						"compartmentId":        "C1",
						"lifecycleState":       "AVAILABLE",
						"computeModel":         "ECPU",
						"computeCount":         respComputeCount,
						"dataStorageSizeInGBs": respStorage,
					})
				case r.Method == http.MethodGet && r.URL.Path == "/20160918/dbSystems/"+dbSystemID:
					respComputeCount := 4
					if tc.wantComputeCount != nil {
						respComputeCount = *tc.wantComputeCount
					}
					respStorage := 256
					if tc.wantDataStorageGB != nil {
						respStorage = *tc.wantDataStorageGB
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"id":                   dbSystemID,
						"compartmentId":        "C1",
						"lifecycleState":       "AVAILABLE",
						"computeModel":         "ECPU",
						"computeCount":         respComputeCount,
						"dataStorageSizeInGBs": respStorage,
					})
				default:
					http.Error(w, "unexpected request: "+r.Method+" "+r.URL.Path, http.StatusNotFound)
				}
			}))
			defer server.Close()

			client := oci_database.DatabaseClient{BaseClient: oci_common.BaseClient{
				HTTPClient: server.Client(),
				Signer:     databaseNoopSigner{},
				Host:       server.URL,
				BasePath:   "20160918",
				UserAgent:  "terraform-provider-oci-test",
			}}

			res := DatabaseDbSystemResource()
			seed := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"availability_domain":     "AD-1",
				"compartment_id":          "C1",
				"compute_model":           "ECPU",
				"compute_count":           4,
				"data_storage_size_in_gb": 256,
				"hostname":                "dbsystem",
				"shape":                   "VM.Standard.x86",
				"ssh_public_keys":         []interface{}{"ssh-rsa test-key"},
				"subnet_id":               "SUBNET1",
			})
			seed.SetId(dbSystemID)

			resourceData, err := schema.InternalMap(res.Schema).Data(seed.State(), tc.diff)
			if err != nil {
				t.Fatalf("failed to build ResourceData with diff: %v", err)
			}

			crud := &DatabaseDbSystemResourceCrud{
				BaseCrud: tfresource.BaseCrud{D: resourceData},
				Client:   &client,
			}

			if err := crud.UpdateWithContext(context.Background()); err != nil {
				t.Fatalf("UpdateWithContext returned an error: %v", err)
			}

			mu.Lock()
			gotReceived := updateReceived
			gotBody := updateBody
			mu.Unlock()

			if !gotReceived {
				t.Fatal("expected UpdateDbSystem HTTP PUT request, got none")
			}

			gotComputeCount, hasComputeCount := gotBody["computeCount"]
			if tc.wantComputeCount == nil {
				if hasComputeCount {
					t.Errorf("UpdateDbSystem unexpectedly sent computeCount=%v when compute_count was unchanged", gotComputeCount)
				}
			} else {
				if !hasComputeCount {
					t.Fatalf("expected UpdateDbSystem to send computeCount=%d, but field was omitted", *tc.wantComputeCount)
				}
				if int(gotComputeCount.(float64)) != *tc.wantComputeCount {
					t.Errorf("UpdateDbSystem computeCount = %v, want %d", gotComputeCount, *tc.wantComputeCount)
				}
			}

			gotStorage, hasStorage := gotBody["dataStorageSizeInGBs"]
			if tc.wantDataStorageGB == nil {
				if hasStorage {
					t.Errorf("UpdateDbSystem unexpectedly sent dataStorageSizeInGBs=%v when data_storage_size_in_gb was unchanged", gotStorage)
				}
			} else {
				if !hasStorage {
					t.Fatalf("expected UpdateDbSystem to send dataStorageSizeInGBs=%d, but field was omitted", *tc.wantDataStorageGB)
				}
				if int(gotStorage.(float64)) != *tc.wantDataStorageGB {
					t.Errorf("UpdateDbSystem dataStorageSizeInGBs = %v, want %d", gotStorage, *tc.wantDataStorageGB)
				}
			}
		})
	}
}
