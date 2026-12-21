package goaviatrix

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const dcfPolicyTestUUID = "123e4567-e89b-12d3-a456-426614174000"

// newDCFPolicyTestClient creates a v2.5 client backed by a test server.
func newDCFPolicyTestClient(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	return &Client{
		HTTPClient:   server.Client(),
		CID:          "test-cid",
		ControllerIP: strings.TrimPrefix(server.URL, "https://"),
	}
}

// TestGetDCFPolicyNotFound verifies that the controller's unknown policy error is mapped to ErrNotFound.
func TestGetDCFPolicyNotFound(t *testing.T) {
	tests := []struct {
		name         string
		status       int
		message      string
		wantNotFound bool
	}{
		{
			name:         "unknown policy",
			status:       http.StatusBadRequest,
			message:      "[AVXERR-DFW-0025] A DCF Policy Block or List with the uuid " + dcfPolicyTestUUID + " does not exist.",
			wantNotFound: true,
		},
		{
			name:         "not found status",
			status:       http.StatusNotFound,
			message:      "not found",
			wantNotFound: true,
		},
		{
			name:    "other bad request",
			status:  http.StatusBadRequest,
			message: "[AVXERR-DFW-0005] Micro-segmentation is not enabled",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client := newDCFPolicyTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/v2.5/api/microseg/policy-list3/"+dcfPolicyTestUUID, r.URL.Path)
				w.WriteHeader(tc.status)
				assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{"message": tc.message, "return": false}))
			}))

			_, listErr := client.GetDCFPolicyList(context.Background(), dcfPolicyTestUUID)
			_, blockErr := client.GetDCFPolicyBlock(context.Background(), dcfPolicyTestUUID)
			require.Error(t, listErr)
			require.Error(t, blockErr)
			if tc.wantNotFound {
				assert.ErrorIs(t, listErr, ErrNotFound)
				assert.ErrorIs(t, blockErr, ErrNotFound)
			} else {
				assert.NotErrorIs(t, listErr, ErrNotFound)
				assert.NotErrorIs(t, blockErr, ErrNotFound)
			}
		})
	}
}

// TestUpdateDCFPolicySendsTerraformMetadata verifies that updates keep the Terraform metadata,
// since the controller replaces the stored metadata on every PUT.
func TestUpdateDCFPolicySendsTerraformMetadata(t *testing.T) {
	var body map[string]any
	client := newDCFPolicyTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, "/v2.5/api/microseg/policy-list3/"+dcfPolicyTestUUID, r.URL.Path)
		body = nil
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{}`))
	}))

	err := client.UpdateDCFPolicyList(context.Background(), &DCFPolicyList{
		UUID:     dcfPolicyTestUUID,
		Name:     "ruleset",
		Policies: []DCFPolicy{{Name: "rule"}},
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"terraform": map[string]any{"resource_type": "terraform-policy-list"}}, body["metadata"])
	policies, ok := body["policies"].([]any)
	require.True(t, ok)
	require.Len(t, policies, 1)
	policy, ok := policies[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, map[string]any{"terraform": map[string]any{"resource_type": "terraform-policy"}}, policy["metadata"])

	err = client.UpdateDCFPolicyBlock(context.Background(), &DCFPolicyBlock{
		UUID:        dcfPolicyTestUUID,
		Name:        "group",
		SubPolicies: []DCFSubPolicy{{List: "ruleset-uuid", Priority: 1}},
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"terraform": map[string]any{"resource_type": "terraform-policy-block"}}, body["metadata"])
	subPolicies, ok := body["sub_policies"].([]any)
	require.True(t, ok)
	require.Len(t, subPolicies, 1)
	subPolicy, ok := subPolicies[0].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, subPolicy, "name")
}
