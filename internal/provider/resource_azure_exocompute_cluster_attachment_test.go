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
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestAzureExocomputeClusterAttachmentTokenRefresh(t *testing.T) {
	const configID = "3b137a42-7ccb-4ce6-b036-64efccd56c6b"
	const clusterID = "fde2ea36-ebad-4a53-b5cc-180caf457a41"
	const manifest = "test-manifest"
	client := newFakeRSCClient(t, func(req fakeGraphQLRequest) string {
		if !strings.Contains(req.Query, "exocomputeClusterConnect(") ||
			string(req.Variables["cloudType"]) != `"AZURE"` ||
			string(req.Variables["clusterName"]) != `"rg/aks"` ||
			string(req.Variables["exocomputeConfigId"]) != fmt.Sprintf("%q", configID) {
			return ""
		}
		return fmt.Sprintf(`{"clusterUuid":%q,"clusterSetupYaml":%q}`, clusterID, manifest)
	})
	resource := resourceAzureExocomputeClusterAttachment()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]interface{}{
		keyClusterName:  "rg/aks",
		keyExocomputeID: configID,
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
