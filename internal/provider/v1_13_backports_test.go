// Copyright 2026 Rubrik, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to
// deal in the Software without restriction, including without limitation the
// rights to use, copy, modify, merge, publish, distribute, sublicense, and/or
// sell copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
// FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER
// DEALINGS IN THE SOFTWARE.

package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	frameworkschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/rubrikinc/rubrik-polaris-sdk-for-go/pkg/polaris"
	"github.com/rubrikinc/rubrik-polaris-sdk-for-go/pkg/polaris/graphql"
)

const releaseTestCloudAccountID = "3b137a42-7ccb-4ce6-b036-64efccd56c6b"

type releaseGraphQLRequest struct {
	Query     string                     `json:"query"`
	Variables map[string]json.RawMessage `json:"variables"`
}

// releaseTestClient directs all SDK calls to a local fake, with no RSC credentials.
func releaseTestClient(t *testing.T, respond func(releaseGraphQLRequest) string) *client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/session":
			// Unsigned test fixture. The SDK only parses the expiry (year 2100).
			fmt.Fprint(w, `{"access_token":"eyJhbGciOiJIUzI1NiJ9.eyJleHAiOjQxMDI0NDQ4MDB9.eA"}`)
		case "/api/graphql":
			var req releaseGraphQLRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("decode GraphQL request: %v", err)
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			if result := respond(req); result != "" {
				fmt.Fprintf(w, `{"data":{"result":%s}}`, result)
				return
			}
			t.Errorf("unexpected GraphQL request: %s", req.Query)
			http.Error(w, "unexpected request", http.StatusBadRequest)
		default:
			t.Errorf("unexpected API path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return &client{polarisClient: &polaris.Client{GQL: graphql.NewTestClient(server)}}
}

// gcpReleaseTestClient provides the three lookups needed to read a GCP project.
// All mutations are unexpected, including any attempt to update the service account.
func gcpReleaseTestClient(t *testing.T, features ...[2]string) *client {
	t.Helper()
	results := make([]string, 0, len(features))
	for _, f := range features {
		results = append(results, fmt.Sprintf(
			`{"project":{"id":%q,"name":"read-back","projectID":"test-project","projectNumber":123},"featureDetail":{"feature":%q,"status":%q}}`,
			releaseTestCloudAccountID, f[0], f[1]))
	}
	return releaseTestClient(t, func(req releaseGraphQLRequest) string {
		switch {
		case strings.Contains(req.Query, "query SdkGolangAllGcpCloudAccountProjectsByFeature"):
			return "[" + strings.Join(results, ",") + "]"
		case strings.Contains(req.Query, "query SdkGolangAllLatestFeaturePermissionsForCloudAccounts"):
			return "[]"
		case strings.Contains(req.Query, "query SdkGolangGcpNativeProjects"):
			return `{"edges":[{"node":{"nativeId":"test-project","organizationName":"example.org"}}]}`
		default:
			return ""
		}
	})
}

func TestGcpProjectStateUpgradeV1(t *testing.T) {
	tests := []struct {
		name     string
		features [][2]string
		want     []interface{}
	}{
		{"Cloud Native Protection only", [][2]string{{"CLOUD_NATIVE_PROTECTION", "CONNECTED"}},
			[]interface{}{map[string]interface{}{keyStatus: "connected"}}},
		{"Different Exocompute status", [][2]string{{"EXOCOMPUTE", "CONNECTING"}, {"CLOUD_NATIVE_PROTECTION", "MISSING_PERMISSIONS"}},
			[]interface{}{map[string]interface{}{keyStatus: "missing-permissions"}}},
		{"No Cloud Native Protection", [][2]string{{"EXOCOMPUTE", "CONNECTED"}}, []interface{}{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := gcpReleaseTestClient(t, tt.features...)
			got, err := resourceGcpProjectStateUpgradeV1(t.Context(), map[string]interface{}{"id": releaseTestCloudAccountID}, client)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got[keyCloudNativeProtection], tt.want) {
				t.Errorf("Cloud Native Protection block: got %#v, want %#v", got[keyCloudNativeProtection], tt.want)
			}
		})
	}
}

func TestGcpProjectRemoveCredentials(t *testing.T) {
	client := gcpReleaseTestClient(t, [2]string{"CLOUD_NATIVE_PROTECTION", "CONNECTED"})
	state := &terraform.InstanceState{
		ID:         releaseTestCloudAccountID,
		Attributes: map[string]string{keyCredentials: "previous-key"},
	}
	diff := &terraform.InstanceDiff{
		Attributes: map[string]*terraform.ResourceAttrDiff{
			keyCredentials: {Old: "previous-key", NewRemoved: true},
		},
	}
	data, err := schema.InternalMap(resourceGcpProject().Schema).Data(state, diff)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := data.GetOk(keyCredentials); ok || !data.HasChange(keyCredentials) {
		t.Fatal("expected a change removing credentials")
	}
	if diags := gcpUpdateProject(t.Context(), data, client); diags.HasError() {
		t.Fatalf("update reported an error: %v", diags)
	}
	if got := data.Get(keyProjectName); got != "read-back" {
		t.Fatalf("expected an RSC read-back, got project name %q", got)
	}
}

func TestAzureExocomputeClusterAttachmentTokenRefresh(t *testing.T) {
	const clusterID = "fde2ea36-ebad-4a53-b5cc-180caf457a41"
	const manifest = "test-manifest"
	client := releaseTestClient(t, func(req releaseGraphQLRequest) string {
		if !strings.Contains(req.Query, "exocomputeClusterConnect(") ||
			string(req.Variables["cloudType"]) != `"AZURE"` ||
			string(req.Variables["clusterName"]) != `"rg/aks"` ||
			string(req.Variables["exocomputeConfigId"]) != fmt.Sprintf("%q", releaseTestCloudAccountID) {
			return ""
		}
		return fmt.Sprintf(`{"clusterUuid":%q,"clusterSetupYaml":%q}`, clusterID, manifest)
	})
	resource := resourceAzureExocomputeClusterAttachment()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		keyClusterName:  "rg/aks",
		keyExocomputeID: releaseTestCloudAccountID,
		keyTokenRefresh: 1,
	})
	if !data.HasChange(keyTokenRefresh) {
		t.Fatal("expected a change to the token refresh counter")
	}
	if diags := resource.UpdateContext(t.Context(), data, client); diags.HasError() {
		t.Fatalf("token refresh reported an error: %v", diags)
	}
	if data.Id() != clusterID || data.Get(keyManifest) != manifest {
		t.Fatal("token refresh did not save the returned cluster ID and manifest")
	}
	if !resource.Schema[keyManifest].Sensitive {
		t.Fatal("manifest must be marked sensitive because it contains a connection token")
	}
}

func TestAzureDevOpsPermissionsRepositoryOnly(t *testing.T) {
	var schemaResponse datasource.SchemaResponse
	newAzureDevOpsPermissionsDataSource().Schema(t.Context(), datasource.SchemaRequest{}, &schemaResponse)
	feature := schemaResponse.Schema.Attributes[keyFeature].(frameworkschema.StringAttribute)
	for _, value := range []string{"AZURE_DEVOPS_REPOSITORY_PROTECTION", "AZURE_DEVOPS_DEVELOPER_COLLABORATION_PROTECTION"} {
		t.Run(value, func(t *testing.T) {
			var response validator.StringResponse
			for _, v := range feature.Validators {
				v.ValidateString(t.Context(), validator.StringRequest{
					Path: path.Root(keyFeature), ConfigValue: types.StringValue(value),
				}, &response)
			}
			if response.Diagnostics.HasError() != (value != "AZURE_DEVOPS_REPOSITORY_PROTECTION") {
				t.Errorf("unexpected validation result: %v", response.Diagnostics)
			}
		})
	}
}
