// Copyright (c) 2026, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package mysql

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_mysql "github.com/oracle/oci-go-sdk/v65/mysql"

	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

type mysqlDbSystemTestSigner struct{}

func (mysqlDbSystemTestSigner) Sign(*http.Request) error { return nil }

func TestMysqlDbSystemVersionUpdate(t *testing.T) {
	const id = "ocid1.mysqldbsystem.oc1..example"
	for _, tc := range []struct {
		name, oldVersion, version, displayName string
		wantVersion                            *string
	}{
		{name: "major upgrade", oldVersion: "8.0.44", version: "8.4.9", displayName: "before", wantVersion: oci_common.String("8.4.9")},
		{name: "patch upgrade", oldVersion: "8.4.8", version: "8.4.9", displayName: "before", wantVersion: oci_common.String("8.4.9")},
		{name: "unrelated update", oldVersion: "8.0.44", version: "8.0.44", displayName: "after"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := MysqlMysqlDbSystemResource()
			config := map[string]interface{}{
				"availability_domain": "AD-1",
				"compartment_id":      "ocid1.compartment.oc1..example",
				"subnet_id":           "ocid1.subnet.oc1..example",
				"shape_name":          "MySQL.2",
				"display_name":        "before",
				"mysql_version":       tc.oldVersion,
			}
			prior := schema.TestResourceDataRaw(t, res.Schema, config)
			prior.SetId(id)
			if err := prior.Set("source", []interface{}{map[string]interface{}{"source_type": "NONE"}}); err != nil {
				t.Fatal(err)
			}
			state := prior.State()
			config["mysql_version"] = tc.version
			config["display_name"] = tc.displayName
			diff, err := res.Diff(context.Background(), state, terraform.NewResourceConfigRaw(config), nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff == nil || diff.Empty() || diff.RequiresNew() || diff.GetDestroy() {
				t.Fatal("expected an in-place update")
			}
			data, err := schema.InternalMap(res.Schema).Data(state, diff)
			if err != nil {
				t.Fatal(err)
			}

			var mu sync.Mutex
			var update oci_mysql.UpdateDbSystemDetails
			var updates int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.URL.Path != "/dbSystems/"+id {
					http.NotFound(w, req)
					return
				}
				switch req.Method {
				case http.MethodPut:
					mu.Lock()
					defer mu.Unlock()
					updates++
					if err := json.NewDecoder(req.Body).Decode(&update); err != nil {
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
					w.WriteHeader(http.StatusAccepted)
				case http.MethodGet:
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(map[string]string{"id": id, "mysqlVersion": tc.version, "lifecycleState": "ACTIVE"})
				default:
					w.WriteHeader(http.StatusMethodNotAllowed)
				}
			}))
			defer server.Close()

			crud := &MysqlMysqlDbSystemResourceCrud{
				BaseCrud: tfresource.BaseCrud{D: data},
				Client: &oci_mysql.DbSystemClient{BaseClient: oci_common.BaseClient{
					HTTPClient: server.Client(),
					Signer:     mysqlDbSystemTestSigner{},
					Host:       server.URL,
					UserAgent:  "terraform-provider-oci-test",
				}},
			}
			if err := crud.Update(); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			defer mu.Unlock()
			if updates != 1 {
				t.Fatalf("update requests = %d, want 1", updates)
			}
			if tc.wantVersion == nil {
				if update.MysqlVersion != nil {
					t.Fatalf("unrelated update sent mysqlVersion %q", *update.MysqlVersion)
				}
			} else if update.MysqlVersion == nil || *update.MysqlVersion != *tc.wantVersion {
				t.Fatalf("update did not send mysqlVersion %q", *tc.wantVersion)
			}
			if crud.Res.Id == nil || *crud.Res.Id != id {
				t.Fatalf("update did not preserve the DB system ID %q", id)
			}
		})
	}
}
