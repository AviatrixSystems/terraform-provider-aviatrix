package aviatrix

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"aviatrix.com/terraform-provider-aviatrix/goaviatrix"
)

func fakeGatewayGroupClient(t *testing.T, group map[string]any) *goaviatrix.Client {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		params := r.URL.Query()
		body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if form, err := url.ParseQuery(string(body)); err == nil {
			for k, v := range form {
				params[k] = v
			}
		}
		var resp map[string]any
		switch action := params.Get("action"); action {
		case "get_api_token":
			resp = map[string]any{"return": true, "results": map[string]any{"api_token": "token"}}
		case "login":
			resp = map[string]any{"return": true, "CID": "cid"}
		case "get_gateway_group_details":
			if params.Get("group_uuid") != group["uuid"] {
				resp = map[string]any{"return": false, "reason": "Gateway group does not exist"}
			} else {
				resp = map[string]any{"return": true, "results": group}
			}
		case "get_gateway_group_details_by_name":
			if params.Get("group_name") != group["group_name"] {
				resp = map[string]any{"return": false, "reason": "Gateway group does not exist"}
			} else {
				resp = map[string]any{"return": true, "results": group}
			}
		default:
			t.Errorf("unexpected action %q", action)
			resp = map[string]any{"return": false, "reason": "unexpected action"}
		}
		assert.NoError(t, json.NewEncoder(w).Encode(resp))
	}))
	t.Cleanup(server.Close)
	client, err := goaviatrix.NewClient("admin", "password", strings.TrimPrefix(server.URL, "https://"), server.Client(), nil)
	require.NoError(t, err)
	return client
}

func TestDataSourceAviatrixGatewayGroupRead(t *testing.T) {
	group := map[string]any{
		"uuid":                 "grp-uuid-1",
		"group_name":           "transit-grp",
		"gw_type":              "transit",
		"cloud_type":           1,
		"account_name":         "aws-acct",
		"vpc_id":               "vpc-123",
		"vendor_name":          "AWS",
		"gw_uuid_list":         []string{"gw-uuid-1", "gw-uuid-2"},
		"primary_gateway_name": "transit-grp-instance-1",
	}

	tests := []struct {
		name    string
		input   map[string]any
		wantErr string
	}{
		{name: "lookup by uuid", input: map[string]any{"group_uuid": "grp-uuid-1"}},
		{name: "lookup by name", input: map[string]any{"group_name": "transit-grp"}},
		{name: "unknown group", input: map[string]any{"group_uuid": "missing"}, wantErr: "gateway group not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := fakeGatewayGroupClient(t, group)
			d := schema.TestResourceDataRaw(t, dataSourceAviatrixGatewayGroup().Schema, tt.input)

			diags := dataSourceAviatrixGatewayGroupRead(context.Background(), d, client)
			if tt.wantErr != "" {
				require.True(t, diags.HasError())
				assert.Contains(t, diags[0].Summary, tt.wantErr)
				return
			}
			require.False(t, diags.HasError(), "%v", diags)

			assert.Equal(t, "grp-uuid-1", d.Id())
			assert.Equal(t, "grp-uuid-1", d.Get("group_uuid"))
			assert.Equal(t, "transit-grp", d.Get("group_name"))
			assert.Equal(t, "transit-grp-instance-1", d.Get("primary_gw_name"))
			assert.Equal(t, "transit", d.Get("gw_type"))
			assert.Equal(t, 1, d.Get("cloud_type"))
			assert.Equal(t, "aws-acct", d.Get("account_name"))
			assert.Equal(t, "vpc-123", d.Get("vpc_id"))
			assert.Equal(t, "AWS", d.Get("vendor_name"))
			assert.ElementsMatch(t, []any{"gw-uuid-1", "gw-uuid-2"}, getSet(d, "gw_uuid_list").List())
		})
	}
}

func TestGroupComputedSchemaHasPrimaryGwName(t *testing.T) {
	for name, res := range map[string]*schema.Resource{
		"aviatrix_transit_group": resourceAviatrixTransitGroup(),
		"aviatrix_spoke_group":   resourceAviatrixSpokeGroup(),
	} {
		s, ok := res.Schema["primary_gw_name"]
		require.True(t, ok, "%s is missing primary_gw_name", name)
		assert.True(t, s.Computed, "%s primary_gw_name must be computed", name)
		assert.False(t, s.Optional || s.Required, "%s primary_gw_name must be read-only", name)
	}
}
