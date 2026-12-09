// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package database

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type vectorUserConfigTestData map[string]interface{}

func (d vectorUserConfigTestData) GetOk(key string) (interface{}, bool) {
	value, ok := d[key]
	return value, ok
}

// issue-routing-tag: database/dbaas-adb
func TestValidateAutonomousDatabaseVectorUserConfig(t *testing.T) {
	validPasswordConfig := vectorUserConfigTestData{
		"db_workload":                   "VEC",
		"source":                        "NONE",
		"vector_user_config":            []interface{}{map[string]interface{}{}},
		"vector_user_config.0.username": "vector_user",
		"vector_user_config.0.password": "Password1",
	}

	validSecretConfig := vectorUserConfigTestData{
		"db_workload":                                "VEC",
		"source":                                     "NONE",
		"vector_user_config":                         []interface{}{map[string]interface{}{}},
		"vector_user_config.0.username":              "vector_user",
		"vector_user_config.0.secret_id":             "ocid1.vaultsecret.oc1..example",
		"vector_user_config.0.secret_version_number": 1,
	}

	testCases := []struct {
		name        string
		data        vectorUserConfigTestData
		wantError   bool
		errorSubstr string
	}{
		{
			name: "password credentials",
			data: validPasswordConfig,
		},
		{
			name: "vault secret credentials",
			data: validSecretConfig,
		},
		{
			name: "admin password and top-level secret version",
			data: vectorUserConfigTestData{
				"admin_password":        "Password1",
				"secret_version_number": 1,
			},
			wantError:   true,
			errorSubstr: "admin_password cannot be used",
		},
		{
			name: "top-level secret version without secret id",
			data: vectorUserConfigTestData{
				"secret_version_number": 1,
			},
			wantError:   true,
			errorSubstr: "secret_version_number requires secret_id",
		},
		{
			name: "password and secret id",
			data: vectorUserConfigTestData{
				"db_workload":                    "VEC",
				"source":                         "NONE",
				"vector_user_config":             []interface{}{map[string]interface{}{}},
				"vector_user_config.0.username":  "vector_user",
				"vector_user_config.0.password":  "Password1",
				"vector_user_config.0.secret_id": "ocid1.vaultsecret.oc1..example",
			},
			wantError:   true,
			errorSubstr: "password cannot be used",
		},
		{
			name: "password and secret version",
			data: vectorUserConfigTestData{
				"db_workload":                                "VEC",
				"source":                                     "NONE",
				"vector_user_config":                         []interface{}{map[string]interface{}{}},
				"vector_user_config.0.username":              "vector_user",
				"vector_user_config.0.password":              "Password1",
				"vector_user_config.0.secret_version_number": 1,
			},
			wantError:   true,
			errorSubstr: "password cannot be used",
		},
		{
			name: "secret version without secret id",
			data: vectorUserConfigTestData{
				"db_workload":                   "VEC",
				"source":                        "NONE",
				"vector_user_config":            []interface{}{map[string]interface{}{}},
				"vector_user_config.0.username": "vector_user",
				"vector_user_config.0.secret_version_number": 1,
			},
			wantError:   true,
			errorSubstr: "secret_version_number requires",
		},
		{
			name: "vector workload without config",
			data: vectorUserConfigTestData{
				"db_workload": "VEC",
				"source":      "NONE",
			},
			wantError:   true,
			errorSubstr: "vector_user_config is required",
		},
		{
			name: "vector database clone without config",
			data: vectorUserConfigTestData{
				"db_workload": "VEC",
				"source":      "DATABASE",
			},
		},
		{
			name: "vector config with non-vector workload",
			data: vectorUserConfigTestData{
				"db_workload":                   "OLTP",
				"source":                        "NONE",
				"vector_user_config":            []interface{}{map[string]interface{}{}},
				"vector_user_config.0.username": "vector_user",
				"vector_user_config.0.password": "Password1",
			},
			wantError:   true,
			errorSubstr: "db_workload is VEC",
		},
		{
			name: "vector config with clone source",
			data: vectorUserConfigTestData{
				"db_workload":                   "VEC",
				"source":                        "BACKUP_FROM_ID",
				"vector_user_config":            []interface{}{map[string]interface{}{}},
				"vector_user_config.0.username": "vector_user",
				"vector_user_config.0.password": "Password1",
			},
			wantError:   true,
			errorSubstr: "source is NONE",
		},
		{
			name: "vector config without username",
			data: vectorUserConfigTestData{
				"db_workload":                   "VEC",
				"source":                        "NONE",
				"vector_user_config":            []interface{}{map[string]interface{}{}},
				"vector_user_config.0.password": "Password1",
			},
			wantError:   true,
			errorSubstr: "username is required",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := validateAutonomousDatabaseCredentials(testCase.data)
			if testCase.wantError {
				if err == nil || !strings.Contains(err.Error(), testCase.errorSubstr) {
					t.Fatalf("expected error containing %q, got %v", testCase.errorSubstr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

// issue-routing-tag: database/dbaas-adb
func TestDatabaseAutonomousDatabaseVectorUserConfigSchemaIsWriteOnly(t *testing.T) {
	vectorUserConfigSchema := DatabaseAutonomousDatabaseResource().Schema["vector_user_config"]
	if vectorUserConfigSchema.Computed {
		t.Fatal("vector_user_config must not be computed because the API does not return its write-only values")
	}
	if vectorUserConfigSchema.ForceNew {
		t.Fatal("vector_user_config replacement must be decided dynamically so VEC-to-non-VEC workload updates can use the API transition")
	}

	vectorUserConfigFields := vectorUserConfigSchema.Elem.(*schema.Resource).Schema
	for _, fieldName := range []string{"password", "secret_id", "secret_version_number", "username"} {
		if vectorUserConfigFields[fieldName].Computed {
			t.Fatalf("vector_user_config.%s must not be computed because the API does not return its write-only value", fieldName)
		}
		if vectorUserConfigFields[fieldName].ForceNew {
			t.Fatalf("vector_user_config.%s replacement must be decided dynamically", fieldName)
		}
	}
}
