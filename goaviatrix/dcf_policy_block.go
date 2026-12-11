package goaviatrix

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// dcfPolicyNotFoundErrorCode is returned by the controller, with HTTP 400, for an unknown DCF policy UUID.
const dcfPolicyNotFoundErrorCode = "AVXERR-DFW-0025"

// isDCFPolicyListOrBlockNotFound reports whether err means that the DCF policy list or block does not exist.
func isDCFPolicyListOrBlockNotFound(err error) bool {
	var statusErr StatusError
	if !errors.As(err, &statusErr) {
		return false
	}
	return statusErr.StatusCode() == http.StatusNotFound ||
		(statusErr.StatusCode() == http.StatusBadRequest && strings.Contains(statusErr.Error(), dcfPolicyNotFoundErrorCode))
}

type DCFPolicyBlock struct {
	Name           string                 `json:"name"`
	SubPolicies    []DCFSubPolicy         `json:"sub_policies"`
	SystemResource bool                   `json:"system_resource,omitempty"`
	UUID           string                 `json:"uuid,omitempty"`
	AttachTo       string                 `json:"attach_to,omitempty"`
	ScopeConfig    *DCFPolicyScopeConfig  `json:"scope_config,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

type DCFPolicyScopeConfig struct {
	ScopeUUIDs []string `json:"scope_uuids"`
}

type DCFPolicyScopeConfigPatch struct {
	ScopeConfig DCFPolicyScopeConfig `json:"scope_config"`
}

type DCFSubPolicy struct {
	Block           string           `json:"block,omitempty"`
	List            string           `json:"list,omitempty"`
	Name            string           `json:"name,omitempty"`
	AttachmentPoint *AttachmentPoint `json:"attachment_point,omitempty"`
	Priority        int              `json:"priority"`
}

type AttachmentPoint struct {
	Name       string `json:"name,omitempty"`
	TargetUUID string `json:"target_uuid,omitempty"`
	UUID       string `json:"uuid,omitempty"`
}

func (c *Client) CreateDCFPolicyBlock(ctx context.Context, policyBlock *DCFPolicyBlock) (string, error) {
	endpoint := "microseg/policy-list3"

	if err := c.resolveAttachmentPointUUIDs(ctx, policyBlock); err != nil {
		return "", err
	}
	setTerraformPolicyBlockMetadata(policyBlock)

	var data DCFPolicyBlock
	err := c.PostAPIContext25(ctx, &data, endpoint, policyBlock)
	if err != nil {
		return "", err
	}

	return data.UUID, nil
}

func (c *Client) GetDCFPolicyBlock(ctx context.Context, uuid string) (*DCFPolicyBlock, error) {
	endpoint := fmt.Sprintf("microseg/policy-list3/%s", uuid)

	var policyBlock DCFPolicyBlock
	err := c.GetAPIContext25(ctx, &policyBlock, endpoint, nil)
	if err != nil {
		if isDCFPolicyListOrBlockNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &policyBlock, nil
}

func (c *Client) UpdateDCFPolicyBlock(ctx context.Context, policyBlock *DCFPolicyBlock) error {
	endpoint := fmt.Sprintf("microseg/policy-list3/%s", policyBlock.UUID)
	if err := c.resolveAttachmentPointUUIDs(ctx, policyBlock); err != nil {
		return err
	}
	setTerraformPolicyBlockMetadata(policyBlock)
	return c.PutAPIContext25(ctx, endpoint, policyBlock)
}

// resolveAttachmentPointUUIDs looks up the UUID of every attachment point in the policy block by its name.
func (c *Client) resolveAttachmentPointUUIDs(ctx context.Context, policyBlock *DCFPolicyBlock) error {
	for _, sp := range policyBlock.SubPolicies {
		if sp.AttachmentPoint != nil && sp.AttachmentPoint.Name != "" {
			attachmentPoint, err := c.GetDCFAttachmentPoint(ctx, sp.AttachmentPoint.Name)
			if err != nil {
				return err
			}
			sp.AttachmentPoint.UUID = attachmentPoint.AttachmentPointID
		}
	}
	return nil
}

// setTerraformPolicyBlockMetadata marks the policy block as managed by Terraform.
// It has to be sent on every write because the controller replaces the stored metadata.
func setTerraformPolicyBlockMetadata(policyBlock *DCFPolicyBlock) {
	policyBlock.Metadata = map[string]interface{}{
		"terraform": map[string]string{
			"resource_type": "terraform-policy-block",
		},
	}
}

func (c *Client) DeleteDCFPolicyBlock(ctx context.Context, uuid string) error {
	endpoint := fmt.Sprintf("microseg/policy-list3/%s", uuid)
	return c.DeleteAPIContext25(ctx, endpoint, nil)
}

// PatchDCFPolicyScopeConfig replaces the scope configuration of a DCF policy object.
func (c *Client) PatchDCFPolicyScopeConfig(ctx context.Context, policyUUID string, scopeUUIDs []string) (*DCFPolicyBlock, error) {
	endpoint := fmt.Sprintf("microseg/policy-list3/%s", policyUUID)
	request := DCFPolicyScopeConfigPatch{
		ScopeConfig: DCFPolicyScopeConfig{ScopeUUIDs: scopeUUIDs},
	}

	var policyBlock DCFPolicyBlock
	if err := c.PatchAPIContext25(ctx, &policyBlock, endpoint, request); err != nil {
		return nil, fmt.Errorf("patching DCF policy scope config %q: %w", policyUUID, err)
	}
	return &policyBlock, nil
}
