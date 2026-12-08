package goaviatrix

import (
	"context"
	"errors"
	"fmt"
)

type KubernetesCluster struct {
	ID                   string                `json:"id,omitempty"`
	ClusterID            string                `json:"cluster_id,omitempty"`
	Credential           *KubernetesCredential `json:"credential,omitempty"`
	Resource             *ClusterResource      `json:"resource,omitempty"`
	GatewayTunnelEnabled bool                  `json:"gateway_tunnel_enabled,omitempty"`
	// IntraClusterInspectionEnabled is populated from responses only. The controller
	// derives it from the intra-cluster cluster list and rejects a request that
	// carries it, so nothing may assign it on the way out; omitempty keeps the
	// zero value off the wire.
	IntraClusterInspectionEnabled bool     `json:"intra_cluster_inspection_enabled,omitempty"`
	OverlayTunnelEnabled          bool     `json:"overlay_tunnel_enabled,omitempty"`
	PodCidrRangesIPv4             []string `json:"pod_cidr_ranges_ipv4,omitempty"`
	// GatewayVip is the overlay_tunnel_gateway_vip attribute. The controller API
	// calls it gateway_vip.
	GatewayVip string `json:"gateway_vip,omitempty"`
	// OverlayTunnelExcludedNamespaces is a pointer so that an empty list can be
	// sent. The controller tells an absent list ("use the kube-system default")
	// apart from an empty one ("exclude nothing"), and with a plain []string plus
	// omitempty the two would be indistinguishable on the wire.
	OverlayTunnelExcludedNamespaces *[]string `json:"overlay_tunnel_excluded_namespaces,omitempty"`
	// OverlayTunnelGenevePort is omitted when 0, which the controller reads as its
	// default, 6081. A PUT without it restores that default.
	OverlayTunnelGenevePort int `json:"overlay_tunnel_geneve_port,omitempty"`
	// OverlayTunnelSkipCidrs needs no pointer: the controller reads an absent
	// list and an empty one alike, as no skip CIDRs, so a PUT without it clears
	// the list.
	OverlayTunnelSkipCidrs []string `json:"overlay_tunnel_skip_cidrs,omitempty"`
	// NodeAgentNamespace is the overlay_tunnel_node_agent_namespace attribute.
	// It is omitted when empty, which the controller reads as its default,
	// avx-system. A PUT without it restores that default.
	NodeAgentNamespace string `json:"node_agent_namespace,omitempty"`
}

type KubernetesCredential struct {
	UseCspCredentials bool   `json:"use_csp_credentials"`
	KubeConfig        string `json:"kube_config,omitempty"`
}

type ClusterResource struct {
	Name         string `json:"name"`
	VpcID        string `json:"vpc_id"`
	Region       string `json:"region"`
	AccountID    string `json:"account_id"`
	AccountName  string `json:"account_name"`
	Project      string `json:"project,omitempty"`
	Compartment  string `json:"compartment,omitempty"`
	Public       bool   `json:"public"`
	Platform     string `json:"platform"`
	Version      string `json:"version"`
	NetworkMode  string `json:"network_mode"`
	EntraIDAuthn bool   `json:"entra_id_authn"`
	Tags         []Tag  `json:"tags,omitempty"`

	PodCidrRangesIPv4 []string `json:"pod_cidr_ranges_ipv4,omitempty"`
}

type Tag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (c *Client) CreateKubernetesCluster(ctx context.Context, kubernetesCluster *KubernetesCluster) error {
	response := map[string]interface{}{}

	err := c.PostAPIContext25(ctx, &response, "k8s/clusters", kubernetesCluster)
	if err == nil {
		id, ok := response["id"].(string)
		if !ok {
			return errors.New("id not found in response")
		}
		kubernetesCluster.ID = id
	}
	return err
}

func (c *Client) UpdateKubernetesCluster(ctx context.Context, id string, kubernetesCluster *KubernetesCluster) error {
	return c.PutAPIContext25(ctx, fmt.Sprintf("k8s/clusters/%s", id), kubernetesCluster)
}

func (c *Client) GetKubernetesCluster(ctx context.Context, id string) (*KubernetesCluster, error) {
	endpoint := fmt.Sprintf("k8s/clusters/%s", id)

	var data KubernetesCluster
	err := c.GetAPIContext25(ctx, &data, endpoint, nil)
	return &data, err
}

func (c *Client) DeleteKubernetesCluster(ctx context.Context, id string) error {
	return c.DeleteAPIContext25(ctx, fmt.Sprintf("k8s/clusters/%s", id), nil)
}
