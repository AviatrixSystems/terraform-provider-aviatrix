package aviatrix

import (
	"context"
	"fmt"
	"net/netip"
	"regexp"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"aviatrix.com/terraform-provider-aviatrix/goaviatrix"
)

var clusterTagValueRegex = regexp.MustCompile(`^[\w\s_.:/=+@-]{0,128}$`)

// dns1123LabelRegex matches a Kubernetes namespace name, a DNS-1123 label, as
// the controller does. The length limit is checked separately.
var dns1123LabelRegex = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

func resourceAviatrixKubernetesCluster() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceAviatrixKubernetesClusterCreate,
		ReadWithoutTimeout:   resourceAviatrixKubernetesClusterRead,
		UpdateWithoutTimeout: resourceAviatrixKubernetesClusterUpdate,
		DeleteWithoutTimeout: resourceAviatrixKubernetesClusterDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: map[string]*schema.Schema{
			"cluster_id": {
				Type:     schema.TypeString,
				Required: true,
				// will be computed if arn is set
				Description: "Id of the kubernetes cluster. For EKS clusters the ARN of the cluster.",
			},
			"use_csp_credentials": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Whether to use the credential of the account.",
			},
			"kube_config": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Kube config file content of the cluster.",
				Sensitive:   true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					// The controller trims all encrypted content, so we need to trim the kube config content before comparing
					oldTrimmed := strings.TrimSpace(old)
					newTrimmed := strings.TrimSpace(new)
					return oldTrimmed == newTrimmed
				},
			},
			"gateway_tunnel_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Whether to enable gateway tunnel for the cluster. Requires controller feature k8s_gateway_tunnel.",
			},
			"intra_cluster_inspection_enabled": {
				Type: schema.TypeBool,
				// Kept only so configurations that still set it keep planning. The value
				// is never sent nor read back; intra_cluster_inspection_active is the output.
				Optional: true,
				Deprecated: "intra_cluster_inspection_enabled has no effect and will be removed in a future release. " +
					"Inspection is managed through the intra-cluster cluster list; read " +
					"intra_cluster_inspection_active for the current state.",
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return true
				},
				Description: "Deprecated, has no effect. Use intra_cluster_inspection_active to read whether " +
					"intra-cluster inspection is orchestrated for this cluster.",
			},
			"intra_cluster_inspection_active": {
				Type:     schema.TypeBool,
				Computed: true,
				Description: "Whether intra-cluster (east-west) traffic inspection is orchestrated for this cluster. " +
					"The controller derives it from the intra-cluster cluster list, which is managed outside this resource.",
			},
			"overlay_tunnel_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Whether overlay tunnel is enabled for the cluster.",
			},
			"pod_cidr_ranges_ipv4": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Description: "List of pod CIDR ranges (IPv4) for the cluster. Set at top level for managed clusters, or inside cluster_details for custom clusters.",
			},
			"overlay_tunnel_gateway_vip": {
				Type:     schema.TypeString,
				Optional: true,
				// The controller rejects a non-IPv4 value, so validating here
				// surfaces the mistake at plan time rather than on apply.
				ValidateFunc: validation.IsIPv4Address,
				Description:  "Virtual IPv4 address that the cluster's worker nodes send overlay tunnel traffic to. Spoke gateways accept tunneled traffic addressed to it, so failover follows the controller's routes without reconfiguring the nodes. Defaults to the controller's default, 192.0.2.1, when omitted. Only used when overlay_tunnel_enabled is true.",
			},
			excludedNamespacesKey: {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Description: "Namespaces whose pods are excluded from the overlay tunnel. Must match the node agent's --exclude-namespaces: if the two disagree, those pods send untunneled but receive tunneled traffic, which breaks connections through the gateway. Defaults to kube-system when omitted; set an empty list to exclude nothing. Only used when overlay_tunnel_enabled is true.",
			},
			"overlay_tunnel_geneve_port": {
				Type:     schema.TypeInt,
				Optional: true,
				// The controller rejects a port outside this range, so validating
				// here surfaces the mistake at plan time rather than on apply.
				ValidateFunc: validation.IsPortNumber,
				Description:  "UDP port on which the cluster's node agents accept overlay tunnel traffic. The spoke gateways send their tunnel traffic to the nodes on this port, but always receive on 6081. Defaults to 6081, the standard GENEVE port, when omitted. Only used when overlay_tunnel_enabled is true.",
			},
			"overlay_tunnel_skip_cidrs": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validateOverlayTunnelSkipCidr,
				},
				Description: "IPv4 CIDRs, like the service CIDR, that the cluster's pods reach without the overlay tunnel. A bare address is a /32. The node agents already skip the pod CIDRs and the CIDRs of the cluster's VPC, which need not be listed. Only used when overlay_tunnel_enabled is true.",
			},
			"overlay_tunnel_node_agent_namespace": {
				Type:     schema.TypeString,
				Optional: true,
				// The controller rejects a name that is not a DNS-1123 label, so
				// validating here surfaces the mistake at plan time rather than on apply.
				ValidateFunc: validation.All(
					validation.StringLenBetween(1, 63),
					validation.StringMatch(dns1123LabelRegex, "must be a valid Kubernetes namespace name"),
				),
				Description: "Namespace the cluster's node agents run in, where the controller writes their configuration. Defaults to avx-system when omitted.",
			},
			"cluster_details": {
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Description: "For custom built clusters that are not managed by the CSP, cluster details must be provided.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"account_name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Name of the account with management privileges over the cluster",
						},
						"account_id": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Account ID owning the cluster",
						},
						"name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Display name of the cluster",
						},
						"vpc_id": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Id of the VPC where the cluster is deployed",
						},
						"region": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Region where the cluster is deployed.",
						},
						"version": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Version of the Kubernetes cluster.",
						},
						"platform": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Platform of the Kubernetes cluster, e.g. kops, kubeadm or any other free string.",
						},
						"is_publicly_accessible": {
							Type:        schema.TypeBool,
							Required:    true,
							Description: "Whether the API server is publicly accessible outside the virtual network.",
						},
						"network_mode": {
							Type:         schema.TypeString,
							Required:     true,
							Description:  "Network mode of the cluster. Possible values are FLAT, OVERLAY.",
							ValidateFunc: validation.StringInSlice([]string{"FLAT", "OVERLAY"}, false),
						},
						"entra_id_authn": {
							Type:        schema.TypeBool,
							Optional:    true,
							Description: "Whether the cluster authenticates clients via EntraID (Azure AD). Applicable to AKS clusters.",
						},
						"project": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Project name if the cluster is deployed in GCP.",
						},
						"compartment": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "Compartment id if the cluster is deployed in OCI.",
						},
						"pod_cidr_ranges_ipv4": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
							Description: "List of pod CIDR ranges (IPv4) for the cluster.",
						},
						"tags": {
							Type:     schema.TypeMap,
							Optional: true,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
							ValidateDiagFunc: func(i any, path cty.Path) diag.Diagnostics {
								tags := mustMap(i)
								for key, value := range tags {
									if !clusterTagValueRegex.MatchString(key) {
										return diag.Errorf("tag key must be alphanumeric or one of _.:/=+@-")
									}
									if !clusterTagValueRegex.MatchString(mustString(value)) {
										return diag.Errorf("tag value must be alphanumeric or one of _.:/=+@-")
									}
								}
								return nil
							},
							Description: "Map of tags.",
						},
					},
				},
			},
		},
	}
}

func marshalKubernetesClusterInput(d *schema.ResourceData) (*goaviatrix.KubernetesCluster, error) {
	kubernetesCluster := &goaviatrix.KubernetesCluster{
		ClusterID: getString(d, "cluster_id"),
		Credential: &goaviatrix.KubernetesCredential{
			UseCspCredentials: getBool(d, "use_csp_credentials"),
			KubeConfig:        getString(d, "kube_config"),
		},
		// intra_cluster_inspection_enabled is read-only and never sent: the
		// controller rejects a request carrying it.
		GatewayTunnelEnabled:    getBool(d, "gateway_tunnel_enabled"),
		OverlayTunnelEnabled:    getBool(d, "overlay_tunnel_enabled"),
		GatewayVip:              getString(d, "overlay_tunnel_gateway_vip"),
		OverlayTunnelGenevePort: getInt(d, "overlay_tunnel_geneve_port"),
		OverlayTunnelSkipCidrs:  getStringList(d, "overlay_tunnel_skip_cidrs"),
		NodeAgentNamespace:      getString(d, "overlay_tunnel_node_agent_namespace"),
	}
	if podCidrRanges, ok := d.GetOk("pod_cidr_ranges_ipv4"); ok {
		for _, v := range mustSlice(podCidrRanges) {
			kubernetesCluster.PodCidrRangesIPv4 = append(kubernetesCluster.PodCidrRangesIPv4, mustString(v))
		}
	}

	kubernetesCluster.OverlayTunnelExcludedNamespaces = overlayTunnelExcludedNamespaces(
		d.GetRawConfig(), getStringList(d, excludedNamespacesKey))

	if clusterDetails, ok := d.GetOk("cluster_details"); ok {
		clusterDetailsMap := mustMap(mustSlice(clusterDetails)[0])
		resource := goaviatrix.ClusterResource{
			AccountName:  mustString(clusterDetailsMap["account_name"]),
			AccountID:    mustString(clusterDetailsMap["account_id"]),
			Name:         mustString(clusterDetailsMap["name"]),
			VpcID:        mustString(clusterDetailsMap["vpc_id"]),
			Region:       mustString(clusterDetailsMap["region"]),
			Version:      mustString(clusterDetailsMap["version"]),
			Platform:     mustString(clusterDetailsMap["platform"]),
			Public:       mustBool(clusterDetailsMap["is_publicly_accessible"]),
			NetworkMode:  mustString(clusterDetailsMap["network_mode"]),
			EntraIDAuthn: mustBool(clusterDetailsMap["entra_id_authn"]),
		}
		if project, ok := clusterDetailsMap["project"]; ok {
			resource.Project = mustString(project)
		}
		if compartment, ok := clusterDetailsMap["compartment"]; ok {
			resource.Compartment = mustString(compartment)
		}
		if podCidrRanges, ok := clusterDetailsMap["pod_cidr_ranges_ipv4"]; ok {
			for _, v := range mustSlice(podCidrRanges) {
				resource.PodCidrRangesIPv4 = append(resource.PodCidrRangesIPv4, mustString(v))
			}
		}
		if tags, ok := clusterDetailsMap["tags"].(map[string]any); ok {
			for key, value := range tags {
				resource.Tags = append(resource.Tags, goaviatrix.Tag{
					Key:   key,
					Value: mustString(value),
				})
			}
		}
		kubernetesCluster.Resource = &resource
	}

	return kubernetesCluster, nil
}

// excludedNamespacesKey is the overlay_tunnel_excluded_namespaces attribute name,
// shared by the schema, the marshalling and its test.
const excludedNamespacesKey = "overlay_tunnel_excluded_namespaces"

// validateOverlayTunnelSkipCidr accepts what the controller accepts for an
// overlay_tunnel_skip_cidrs entry: an IPv4 CIDR, host bits allowed, or a bare
// IPv4 address, which is a /32.
func validateOverlayTunnelSkipCidr(i any, k string) ([]string, []error) {
	v, ok := i.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected type of %q to be string", k)}
	}
	if prefix, err := netip.ParsePrefix(v); err == nil && prefix.Addr().Is4() {
		return nil, nil
	}
	if addr, err := netip.ParseAddr(v); err == nil && addr.Is4() {
		return nil, nil
	}
	return nil, []error{fmt.Errorf("expected %s to contain an IPv4 CIDR or address, got: %q", k, v)}
}

// overlayTunnelExcludedNamespaces decides what to send for
// overlay_tunnel_excluded_namespaces: nil when the attribute is absent from the
// configuration, otherwise the configured list, empty or not.
//
// The controller reads an absent list as "apply the kube-system default" and an
// empty one as "exclude nothing", so the two must not be conflated. That rules out
// d.GetOk, which reports an empty list as unset, hence reading the raw config
// here. It is also why the field on the request is a pointer.
//
// rawConfig is null on any path that has no configuration to consult — during a
// unit test, and for a data source or import — and go-cty panics rather than
// returning a null attribute if GetAttr is called on it, so that case is checked
// first. Nothing to consult means nothing to send.
func overlayTunnelExcludedNamespaces(rawConfig cty.Value, configured []string) *[]string {
	if rawConfig.IsNull() || rawConfig.GetAttr(excludedNamespacesKey).IsNull() {
		return nil
	}
	if configured == nil {
		// getStringList yields nil for an empty list; send [] so the controller
		// sees "exclude nothing" rather than "not configured".
		configured = []string{}
	}
	return &configured
}

func resourceAviatrixKubernetesClusterCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := mustClient(meta)

	kubernetesCluster, err := marshalKubernetesClusterInput(d)
	if err != nil {
		return diag.Errorf("failed to marshal kubernetes cluster: %v", err)
	}
	if err := client.CreateKubernetesCluster(ctx, kubernetesCluster); err != nil {
		return diag.Errorf("failed to create kubernetes cluster: %s", err)
	}

	d.SetId(kubernetesCluster.ID)
	return resourceAviatrixKubernetesClusterRead(ctx, d, meta)
}

func resourceAviatrixKubernetesClusterRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := mustClient(meta)

	kubernetesCluster, err := client.GetKubernetesCluster(ctx, d.Id())
	if err != nil {
		d.SetId("")
		return nil
	}
	mustSet(d, "cluster_id", kubernetesCluster.ClusterID)
	mustSet(d, "gateway_tunnel_enabled", kubernetesCluster.GatewayTunnelEnabled)
	mustSet(d, "intra_cluster_inspection_active", kubernetesCluster.IntraClusterInspectionEnabled)
	mustSet(d, "overlay_tunnel_enabled", kubernetesCluster.OverlayTunnelEnabled)
	if len(kubernetesCluster.PodCidrRangesIPv4) > 0 {
		mustSet(d, "pod_cidr_ranges_ipv4", kubernetesCluster.PodCidrRangesIPv4)
	}
	mustSet(d, "overlay_tunnel_gateway_vip", kubernetesCluster.GatewayVip)
	if kubernetesCluster.OverlayTunnelExcludedNamespaces != nil {
		mustSet(d, excludedNamespacesKey, *kubernetesCluster.OverlayTunnelExcludedNamespaces)
	}
	mustSet(d, "overlay_tunnel_geneve_port", kubernetesCluster.OverlayTunnelGenevePort)
	mustSet(d, "overlay_tunnel_skip_cidrs", kubernetesCluster.OverlayTunnelSkipCidrs)
	mustSet(d, "overlay_tunnel_node_agent_namespace", kubernetesCluster.NodeAgentNamespace)
	if kubernetesCluster.Credential != nil {
		credential := kubernetesCluster.Credential
		mustSet(d, "use_csp_credentials", credential.UseCspCredentials)
		mustSet(d, "kube_config", credential.KubeConfig)
	}
	if kubernetesCluster.Resource != nil {
		details := make(map[string]any)
		resource := kubernetesCluster.Resource
		details["account_name"] = resource.AccountName
		details["account_id"] = resource.AccountID
		details["name"] = resource.Name
		details["vpc_id"] = resource.VpcID
		details["region"] = resource.Region
		details["version"] = resource.Version
		details["platform"] = resource.Platform
		details["is_publicly_accessible"] = resource.Public
		details["network_mode"] = resource.NetworkMode
		details["entra_id_authn"] = resource.EntraIDAuthn
		if len(resource.Project) > 0 {
			details["project"] = resource.Project
		}
		if len(resource.Compartment) > 0 {
			details["compartment"] = resource.Compartment
		}
		if len(resource.PodCidrRangesIPv4) > 0 {
			details["pod_cidr_ranges_ipv4"] = resource.PodCidrRangesIPv4
		}
		if len(resource.Tags) > 0 {
			tags := make(map[string]any)
			for _, tag := range resource.Tags {
				tags[tag.Key] = tag.Value
			}
			details["tags"] = tags
		}
		mustSet(d, "cluster_details", []map[string]any{details})
	}

	return nil
}

func resourceAviatrixKubernetesClusterUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := mustClient(meta)

	kubernetesCluster, err := marshalKubernetesClusterInput(d)
	if err != nil {
		return diag.Errorf("failed to marshal kubernetes cluster: %v", err)
	}
	if err := client.UpdateKubernetesCluster(ctx, d.Id(), kubernetesCluster); err != nil {
		return diag.Errorf("failed to update kubernetes cluster: %v", err)
	}
	return resourceAviatrixKubernetesClusterRead(ctx, d, meta)
}

func resourceAviatrixKubernetesClusterDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := mustClient(meta)

	err := client.DeleteKubernetesCluster(ctx, d.Id())
	if err != nil {
		return diag.Errorf("failed to delete kubernetes cluster: %v", err)
	}

	return nil
}
