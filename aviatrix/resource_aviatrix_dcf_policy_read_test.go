package aviatrix

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"aviatrix.com/terraform-provider-aviatrix/goaviatrix"
)

const dcfReadTestUUID = "123e4567-e89b-12d3-a456-426614174000"

// newDCFReadTestClient returns a client whose GET of the DCF policy dcfReadTestUUID answers with status and body.
func newDCFReadTestClient(t *testing.T, status int, body string) *goaviatrix.Client {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v2.5/api/microseg/policy-list3/"+dcfReadTestUUID, r.URL.Path)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return &goaviatrix.Client{
		HTTPClient:   server.Client(),
		CID:          "test-cid",
		ControllerIP: strings.TrimPrefix(server.URL, "https://"),
	}
}

const dcfNotFoundBody = `{"message": "[AVXERR-DFW-0025] A DCF Policy Block or List with the uuid ` + dcfReadTestUUID + ` does not exist.", "return": false}`

func TestDCFRulesetReadSetsAttachTo(t *testing.T) {
	tests := []struct {
		name         string
		response     string
		wantAttachTo string
	}{
		{
			name:         "attached to a different attachment point",
			response:     `{"uuid": "` + dcfReadTestUUID + `", "name": "ruleset", "attach_to": "controller-ap", "policies": []}`,
			wantAttachTo: "controller-ap",
		},
		{
			name:         "detached",
			response:     `{"uuid": "` + dcfReadTestUUID + `", "name": "ruleset", "policies": []}`,
			wantAttachTo: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceAviatrixDCFRuleset().Schema, map[string]any{
				"name":      "ruleset",
				"attach_to": "config-ap",
			})
			d.SetId(dcfReadTestUUID)

			diags := resourceAviatrixDCFRulesetRead(context.Background(), d, newDCFReadTestClient(t, http.StatusOK, tc.response))

			require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
			assert.Equal(t, tc.wantAttachTo, d.Get("attach_to"))
			assert.Equal(t, false, d.Get("system_resource"))
		})
	}
}

func TestDCFRulesetReadRemovesDeletedRuleset(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceAviatrixDCFRuleset().Schema, map[string]any{"name": "ruleset"})
	d.SetId(dcfReadTestUUID)

	diags := resourceAviatrixDCFRulesetRead(context.Background(), d, newDCFReadTestClient(t, http.StatusBadRequest, dcfNotFoundBody))

	require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	assert.Empty(t, d.Id())
}

func TestDCFPolicyGroupReadReplacesSubPolicies(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceAviatrixDCFPolicyGroup().Schema, map[string]any{
		"name": "group",
		"ruleset_reference": []any{
			map[string]any{"priority": 1, "target_uuid": "removed-ruleset"},
			map[string]any{"priority": 2, "target_uuid": "kept-ruleset"},
		},
		"policy_group_reference": []any{
			map[string]any{"priority": 3, "target_uuid": "removed-group"},
		},
	})
	d.SetId(dcfReadTestUUID)
	response := `{
		"uuid": "` + dcfReadTestUUID + `",
		"name": "group",
		"attach_to": "parent-ap",
		"sub_policies": [
			{"priority": 2, "list": "kept-ruleset"},
			{"priority": 4, "attachment_point": {"name": "ap", "uuid": "ap-uuid", "target_uuid": "ap-target"}}
		]
	}`

	diags := resourceAviatrixDCFPolicyGroupRead(context.Background(), d, newDCFReadTestClient(t, http.StatusOK, response))

	require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	assert.Equal(t, "parent-ap", d.Get("attach_to"))
	rulesets := mustSchemaSet(d.Get("ruleset_reference")).List()
	require.Len(t, rulesets, 1)
	assert.Equal(t, map[string]any{"priority": 2, "target_uuid": "kept-ruleset"}, rulesets[0])
	assert.Empty(t, mustSchemaSet(d.Get("policy_group_reference")).List())
	attachmentPoints := mustSchemaSet(d.Get("attachment_point")).List()
	require.Len(t, attachmentPoints, 1)
	assert.Equal(t, map[string]any{"priority": 4, "name": "ap", "uuid": "ap-uuid", "target_uuid": "ap-target"}, attachmentPoints[0])
}

func TestDCFPolicyGroupReadRemovesDeletedGroup(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceAviatrixDCFPolicyGroup().Schema, map[string]any{"name": "group"})
	d.SetId(dcfReadTestUUID)

	diags := resourceAviatrixDCFPolicyGroupRead(context.Background(), d, newDCFReadTestClient(t, http.StatusBadRequest, dcfNotFoundBody))

	require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	assert.Empty(t, d.Id())
}
