package aviatrix

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"aviatrix.com/terraform-provider-aviatrix/goaviatrix"
)

const (
	ValidKubeconfig = `apiVersion: v1
clusters:
- cluster:
    server: https://127.0.0.1:1234
  name: mycluster
contexts:
- context:
    cluster: mycluster
    user: myuser
  name: muser@mycluster
current-context: muser@mycluster
kind: Config
preferences: {}
users:
- name: myuser
  user:
    token: thisisnotasecret`

	// GatewayTunnelFeatureConfig enables the k8s_gateway_tunnel controller feature, which
	// gates gateway_tunnel_enabled. Tests that set the flag must prepend this
	// and depend on it, so the feature is enabled before the cluster is created and switched
	// back off when terraform destroys the test resources.
	GatewayTunnelFeatureConfig = `
					resource "aviatrix_config_feature" "k8s_gateway_tunnel" {
						feature_name = "k8s_gateway_tunnel"
						is_enabled   = true
					}
				`

	InvalidKubeconfig = `apiVersion: v1
clusters:
- cluster:
    server: https://127.0.0.1:1234
  name: mycluster
contexts:
- context:
    cluster: mycluster
    user: myuser
  name: muser@mycluster
current-context: muser@mycluster
kind: Config
preferences: {}
users:
- name: myuser
  user:
    exec:
      command: rm
        args: ["-rf", "/"]
apiVersion: v1
installHint: none
provideClusterInfo: false`
)

func TestAccAviatrixKubernetesCluster_basic(t *testing.T) {
	if os.Getenv("SKIP_KUBERNETES_CLUSTER") == "yes" {
		t.Skip("Skipping kubernetes cluster test as SKIP_KUBERNETES_CLUSTER is set")
	}

	resourceName := "aviatrix_kubernetes_cluster.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckAviatrixKubernetesClusterDestroy(resourceName),
		Steps: []resource.TestStep{
			{
				Config: `
					resource "aviatrix_kubernetes_cluster" "test" {
						cluster_id = "test-cluster-id"
						use_csp_credentials = true
					}
				`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAviatrixKubernetesClusterExists(resourceName, goaviatrix.KubernetesCluster{
						ClusterID: "test-cluster-id",
						Credential: &goaviatrix.KubernetesCredential{
							UseCspCredentials: true,
						},
					}),
					resource.TestCheckResourceAttr(resourceName, "cluster_id", "test-cluster-id"),
					resource.TestCheckResourceAttr(resourceName, "use_csp_credentials", "true"),
					resource.TestCheckResourceAttr(resourceName, "intra_cluster_inspection_active", "false"),
				),
			},
		},
	})
}

func TestAccAviatrixKubernetesCluster_AWS_ARN(t *testing.T) {
	if os.Getenv("SKIP_KUBERNETES_CLUSTER") == "yes" {
		t.Skip("Skipping kubernetes cluster test as SKIP_KUBERNETES_CLUSTER is set")
	}

	resourceName := "aviatrix_kubernetes_cluster.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckAviatrixKubernetesClusterDestroy(resourceName),
		Steps: []resource.TestStep{
			{
				Config: `
					resource "aviatrix_kubernetes_cluster" "test" {
						cluster_id = "arn:aws:eks:us-west-2:123456789012:cluster/test-cluster-id"
						use_csp_credentials = true
					}
				`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAviatrixKubernetesClusterExists(resourceName, goaviatrix.KubernetesCluster{
						ClusterID: "arn:aws:eks:us-west-2:123456789012:cluster/test-cluster-id",
						Credential: &goaviatrix.KubernetesCredential{
							UseCspCredentials: true,
						},
					}),
					resource.TestCheckResourceAttr(resourceName, "cluster_id", "arn:aws:eks:us-west-2:123456789012:cluster/test-cluster-id"),
					resource.TestCheckResourceAttr(resourceName, "use_csp_credentials", "true"),
				),
			},
		},
	})
}

func TestAccAviatrixKubernetesCluster_kubeconfig(t *testing.T) {
	if os.Getenv("SKIP_KUBERNETES_CLUSTER") == "yes" {
		t.Skip("Skipping kubernetes cluster test as SKIP_KUBERNETES_CLUSTER is set")
	}

	resourceName := "aviatrix_kubernetes_cluster.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckAviatrixKubernetesClusterDestroy(resourceName),

		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "aviatrix_kubernetes_cluster" "test" {
	cluster_id = "test-cluster-id2"
	kube_config = <<EOT
%s
EOT
}`, ValidKubeconfig),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAviatrixKubernetesClusterExists(resourceName, goaviatrix.KubernetesCluster{
						ClusterID: "test-cluster-id2",
						Credential: &goaviatrix.KubernetesCredential{
							KubeConfig: ValidKubeconfig + "\n",
						},
					}),
					resource.TestCheckResourceAttr(resourceName, "cluster_id", "test-cluster-id2"),
					resource.TestCheckResourceAttr(resourceName, "use_csp_credentials", "false"),
					resource.TestCheckResourceAttr(resourceName, "kube_config", ValidKubeconfig+"\n"),
				),
			},
		},
	})
}

func TestAccAviatrixKubernetesCluster_reject_invalidkubeconfig(t *testing.T) {
	if os.Getenv("SKIP_KUBERNETES_CLUSTER") == "yes" {
		t.Skip("Skipping kubernetes cluster test as SKIP_KUBERNETES_CLUSTER is set")
	}

	resourceName := "aviatrix_kubernetes_cluster.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckAviatrixKubernetesClusterDestroy(resourceName),

		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "aviatrix_kubernetes_cluster" "test" {
	cluster_id = "test-cluster-id3"
	kube_config = <<EOT
%s
EOT
}`, InvalidKubeconfig),
				ExpectError: regexp.MustCompile("invalid content"),
			},
		},
	})
}

func TestAccAviatrixKubernetesCluster_resource(t *testing.T) {
	if os.Getenv("SKIP_KUBERNETES_CLUSTER") == "yes" {
		t.Skip("Skipping kubernetes cluster test as SKIP_KUBERNETES_CLUSTER is set")
	}

	resourceName := "aviatrix_kubernetes_cluster.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckAviatrixKubernetesClusterDestroy(resourceName),

		Steps: []resource.TestStep{
			{
				Config: `
				resource "aviatrix_kubernetes_cluster" "test" {
					cluster_id = "test-cluster-id4"
					use_csp_credentials = true
					cluster_details {
						account_name = "test-account"
						account_id = "test-account-id"
						name = "test-name"
						region = "test-region"
						vpc_id = "test-vpc"
						platform = "test-platform"
						version = "test-version"
						network_mode = "OVERLAY"
						is_publicly_accessible = true
						entra_id_authn = true
						pod_cidr_ranges_ipv4 = ["10.244.0.0/16"]
						tags = {
							"key1" = "value1"
						}
					}
				}`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAviatrixKubernetesClusterExists(resourceName, goaviatrix.KubernetesCluster{
						ClusterID: "test-cluster-id4",
						Credential: &goaviatrix.KubernetesCredential{
							UseCspCredentials: true,
						},
						Resource: &goaviatrix.ClusterResource{
							Name:              "test-name",
							Region:            "test-region",
							VpcID:             "test-vpc",
							AccountID:         "test-account-id",
							AccountName:       "test-account",
							Platform:          "test-platform",
							Version:           "test-version",
							NetworkMode:       "OVERLAY",
							Public:            true,
							EntraIDAuthn:      true,
							PodCidrRangesIPv4: []string{"10.244.0.0/16"},
							Tags: []goaviatrix.Tag{
								{
									Key:   "key1",
									Value: "value1",
								},
							},
						},
					}),
					resource.TestCheckResourceAttr(resourceName, "cluster_id", "test-cluster-id4"),
					resource.TestCheckResourceAttr(resourceName, "use_csp_credentials", "true"),
					resource.TestCheckResourceAttr(resourceName, "intra_cluster_inspection_active", "false"),
					resource.TestCheckResourceAttr(resourceName, "cluster_details.0.account_name", "test-account"),
					resource.TestCheckResourceAttr(resourceName, "cluster_details.0.entra_id_authn", "true"),
					resource.TestCheckResourceAttr(resourceName, "cluster_details.0.pod_cidr_ranges_ipv4.0", "10.244.0.0/16"),
				),
			},
		},
	})
}

func TestAccAviatrixKubernetesCluster_update(t *testing.T) {
	if os.Getenv("SKIP_KUBERNETES_CLUSTER") == "yes" {
		t.Skip("Skipping kubernetes cluster test as SKIP_KUBERNETES_CLUSTER is set")
	}

	resourceName := "aviatrix_kubernetes_cluster.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckAviatrixKubernetesClusterDestroy(resourceName),
		Steps: []resource.TestStep{
			{
				Config: `
					resource "aviatrix_kubernetes_cluster" "test" {
						cluster_id = "test-cluster-id6"
						use_csp_credentials = true
					}
				`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAviatrixKubernetesClusterExists(resourceName, goaviatrix.KubernetesCluster{
						ClusterID: "test-cluster-id6",
						Credential: &goaviatrix.KubernetesCredential{
							UseCspCredentials: true,
						},
					}),
					resource.TestCheckResourceAttr(resourceName, "cluster_id", "test-cluster-id6"),
					resource.TestCheckResourceAttr(resourceName, "use_csp_credentials", "true"),
					resource.TestCheckResourceAttr(resourceName, "gateway_tunnel_enabled", "false"),
					resource.TestCheckResourceAttr(resourceName, "intra_cluster_inspection_active", "false"),
				),
			},
			{
				Config: GatewayTunnelFeatureConfig + `
					resource "aviatrix_kubernetes_cluster" "test" {
						cluster_id = "test-cluster-id6"
						use_csp_credentials = false
						gateway_tunnel_enabled = true
						depends_on = [aviatrix_config_feature.k8s_gateway_tunnel]
					}
				`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAviatrixKubernetesClusterExists(resourceName, goaviatrix.KubernetesCluster{
						ClusterID: "test-cluster-id6",
						Credential: &goaviatrix.KubernetesCredential{
							UseCspCredentials: false,
						},
						GatewayTunnelEnabled: true,
					}),
					resource.TestCheckResourceAttr(resourceName, "cluster_id", "test-cluster-id6"),
					resource.TestCheckResourceAttr(resourceName, "use_csp_credentials", "false"),
					resource.TestCheckResourceAttr(resourceName, "gateway_tunnel_enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "intra_cluster_inspection_active", "false"),
				),
			},
		},
	})
}

func TestAccAviatrixKubernetesCluster_gatewayTunnelEnabled(t *testing.T) {
	if os.Getenv("SKIP_KUBERNETES_CLUSTER") == "yes" {
		t.Skip("Skipping kubernetes cluster test as SKIP_KUBERNETES_CLUSTER is set")
	}

	resourceName := "aviatrix_kubernetes_cluster.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckAviatrixKubernetesClusterDestroy(resourceName),
		Steps: []resource.TestStep{
			{
				Config: GatewayTunnelFeatureConfig + `
					resource "aviatrix_kubernetes_cluster" "test" {
						cluster_id = "test-cluster-id-gw"
						use_csp_credentials = true
						gateway_tunnel_enabled = true
						depends_on = [aviatrix_config_feature.k8s_gateway_tunnel]
					}
				`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAviatrixKubernetesClusterExists(resourceName, goaviatrix.KubernetesCluster{
						ClusterID: "test-cluster-id-gw",
						Credential: &goaviatrix.KubernetesCredential{
							UseCspCredentials: true,
						},
						GatewayTunnelEnabled: true,
					}),
					resource.TestCheckResourceAttr(resourceName, "cluster_id", "test-cluster-id-gw"),
					resource.TestCheckResourceAttr(resourceName, "gateway_tunnel_enabled", "true"),
				),
			},
		},
	})
}

func TestAccAviatrixKubernetesCluster_intraClusterInspectionEnabled(t *testing.T) {
	if os.Getenv("SKIP_KUBERNETES_CLUSTER") == "yes" {
		t.Skip("Skipping kubernetes cluster test as SKIP_KUBERNETES_CLUSTER is set")
	}

	resourceName := "aviatrix_kubernetes_cluster.test"

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t) },
		Providers:    testAccProviders,
		CheckDestroy: testAccCheckAviatrixKubernetesClusterDestroy(resourceName),
		Steps: []resource.TestStep{
			{
				// intra_cluster_inspection_enabled is a deprecated, no-effect input:
				// the controller derives the state from the intra-cluster cluster
				// list, which is managed outside this resource, and reports it in
				// intra_cluster_inspection_active.
				Config: `
					resource "aviatrix_kubernetes_cluster" "test" {
						cluster_id = "test-cluster-id-intracluster"
						use_csp_credentials = true
						intra_cluster_inspection_enabled = true
					}
				`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "intra_cluster_inspection_enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "intra_cluster_inspection_active", "false"),
				),
			},
			{
				Config: `
					resource "aviatrix_kubernetes_cluster" "test" {
						cluster_id = "test-cluster-id-intracluster"
						use_csp_credentials = true
					}
				`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAviatrixKubernetesClusterExists(resourceName, goaviatrix.KubernetesCluster{
						ClusterID: "test-cluster-id-intracluster",
						Credential: &goaviatrix.KubernetesCredential{
							UseCspCredentials: true,
						},
					}),
					resource.TestCheckResourceAttr(resourceName, "cluster_id", "test-cluster-id-intracluster"),
					resource.TestCheckResourceAttr(resourceName, "intra_cluster_inspection_active", "false"),
				),
			},
		},
	})
}

func TestAccAviatrixKubernetesCluster_overlayTunnelEnabled(t *testing.T) {
	if os.Getenv("SKIP_KUBERNETES_CLUSTER") == "yes" {
		t.Skip("Skipping kubernetes cluster test as SKIP_KUBERNETES_CLUSTER is set")
	}

	resourceName := "aviatrix_kubernetes_cluster.test"

	resource.Test(t, resource.TestCase{
		PreCheck: func() { testAccPreCheck(t) },
		// The shared testAccProvider, because the checks read its Meta().
		ProviderFactories: map[string]func() (*schema.Provider, error){
			"aviatrix": func() (*schema.Provider, error) { return testAccProvider, nil },
		},
		CheckDestroy: testAccCheckAviatrixKubernetesClusterDestroy(resourceName),
		Steps: []resource.TestStep{
			{
				Config: `
					resource "aviatrix_kubernetes_cluster" "test" {
						cluster_id = "test-cluster-id-overlay"
						use_csp_credentials = true
						overlay_tunnel_enabled = true
						pod_cidr_ranges_ipv4 = ["10.244.0.0/16", "10.245.0.0/16"]
						overlay_tunnel_gateway_vip = "10.0.0.100"
						overlay_tunnel_excluded_namespaces = ["kube-system", "monitoring"]
						overlay_tunnel_geneve_port = 6082
						overlay_tunnel_skip_cidrs = ["10.96.0.0/12", "169.254.169.254"]
						overlay_tunnel_node_agent_namespace = "aviatrix-agent"
					}
				`,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAviatrixKubernetesClusterExists(resourceName, goaviatrix.KubernetesCluster{
						ClusterID: "test-cluster-id-overlay",
						Credential: &goaviatrix.KubernetesCredential{
							UseCspCredentials: true,
						},
						OverlayTunnelEnabled:            true,
						PodCidrRangesIPv4:               []string{"10.244.0.0/16", "10.245.0.0/16"},
						GatewayVip:                      "10.0.0.100",
						OverlayTunnelExcludedNamespaces: &[]string{"kube-system", "monitoring"},
						OverlayTunnelGenevePort:         6082,
						OverlayTunnelSkipCidrs:          []string{"10.96.0.0/12", "169.254.169.254"},
						NodeAgentNamespace:              "aviatrix-agent",
					}),
					resource.TestCheckResourceAttr(resourceName, "cluster_id", "test-cluster-id-overlay"),
					resource.TestCheckResourceAttr(resourceName, "overlay_tunnel_enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "pod_cidr_ranges_ipv4.0", "10.244.0.0/16"),
					resource.TestCheckResourceAttr(resourceName, "pod_cidr_ranges_ipv4.1", "10.245.0.0/16"),
					resource.TestCheckResourceAttr(resourceName, "overlay_tunnel_gateway_vip", "10.0.0.100"),
					resource.TestCheckResourceAttr(resourceName, "overlay_tunnel_excluded_namespaces.0", "kube-system"),
					resource.TestCheckResourceAttr(resourceName, "overlay_tunnel_excluded_namespaces.1", "monitoring"),
					resource.TestCheckResourceAttr(resourceName, "overlay_tunnel_geneve_port", "6082"),
					resource.TestCheckResourceAttr(resourceName, "overlay_tunnel_skip_cidrs.0", "10.96.0.0/12"),
					resource.TestCheckResourceAttr(resourceName, "overlay_tunnel_skip_cidrs.1", "169.254.169.254"),
					resource.TestCheckResourceAttr(resourceName, "overlay_tunnel_node_agent_namespace", "aviatrix-agent"),
				),
			},
		},
	})
}

func testAccCheckAviatrixKubernetesClusterDestroy(name string) func(state *terraform.State) error {
	return func(s *terraform.State) error {
		resource, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("Not found: %s", name)
		}
		if resource.Primary == nil || len(resource.Primary.ID) == 0 {
			return fmt.Errorf("No ID is set")
		}
		client := mustClient(testAccProvider.Meta())
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		cluster, err := client.GetKubernetesCluster(ctx, resource.Primary.ID)
		if err == nil {
			return fmt.Errorf("Expected an error")
		}
		if !strings.Contains(err.Error(), "not found") {
			return fmt.Errorf("The object is still found after being destroyed: %v", cluster)
		}
		return nil
	}
}

func testAccCheckAviatrixKubernetesClusterExists(name string, expected goaviatrix.KubernetesCluster) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resource, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("Not found: %s", name)
		}
		if resource.Primary == nil || len(resource.Primary.ID) == 0 {
			return fmt.Errorf("No ID is set")
		}

		client := mustClient(testAccProvider.Meta())
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		actual, err := client.GetKubernetesCluster(ctx, resource.Primary.ID)
		if err != nil {
			return fmt.Errorf("could not find cluster with resource id %s: %w", resource.Primary.ID, err)
		}

		if diff := cmp.Diff(expected, *actual,
			// Ignore the ID field
			cmp.FilterPath(func(path cmp.Path) bool {
				return path.String() == "ID"
			}, cmp.Ignore())); len(diff) > 0 {
			return fmt.Errorf("difference found between expected and actual cluster: %s", diff)
		}
		return nil
	}
}

// TestKubernetesClusterOverlayTunnelGatewayVipValidation checks the plan-time
// validation on overlay_tunnel_gateway_vip. The controller rejects anything that
// is not IPv4 -- the gateway datapath keys self_ips_v4 on a 4-byte address -- so
// catching it here reports the mistake against the attribute instead of failing
// the apply.
func TestKubernetesClusterOverlayTunnelGatewayVipValidation(t *testing.T) {
	validate := resourceAviatrixKubernetesCluster().Schema["overlay_tunnel_gateway_vip"].ValidateFunc
	if validate == nil {
		t.Fatal("overlay_tunnel_gateway_vip should have a ValidateFunc")
	}

	tests := []struct {
		name    string
		input   any
		wantErr bool
	}{
		{name: "valid ipv4", input: "10.0.0.100", wantErr: false},
		{name: "ipv6 rejected", input: "2001:db8::1", wantErr: true},
		{name: "not an address rejected", input: "not-an-ip", wantErr: true},
		{name: "octet out of range rejected", input: "10.0.0.256", wantErr: true},
		{name: "cidr rejected", input: "10.0.0.1/32", wantErr: true},
		{name: "empty rejected", input: "", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := validate(tc.input, "overlay_tunnel_gateway_vip")
			gotErr := len(errs) > 0
			if gotErr != tc.wantErr {
				t.Fatalf("overlay_tunnel_gateway_vip validation of %q: got err=%v (%v), want err=%v",
					tc.input, gotErr, errs, tc.wantErr)
			}
		})
	}
}

// TestKubernetesClusterGenevePortValidation checks the plan-time validation on
// overlay_tunnel_geneve_port, which mirrors the controller's 1-65535 range. An
// omitted port is not validated; it is sent as absent, the controller's 6081.
func TestKubernetesClusterGenevePortValidation(t *testing.T) {
	validate := resourceAviatrixKubernetesCluster().Schema["overlay_tunnel_geneve_port"].ValidateFunc
	if validate == nil {
		t.Fatal("overlay_tunnel_geneve_port should have a ValidateFunc")
	}

	tests := []struct {
		name    string
		input   any
		wantErr bool
	}{
		{name: "standard port", input: 6081, wantErr: false},
		{name: "lowest port", input: 1, wantErr: false},
		{name: "highest port", input: 65535, wantErr: false},
		{name: "zero rejected", input: 0, wantErr: true},
		{name: "above range rejected", input: 65536, wantErr: true},
		{name: "negative rejected", input: -1, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := validate(tc.input, "overlay_tunnel_geneve_port")
			gotErr := len(errs) > 0
			if gotErr != tc.wantErr {
				t.Fatalf("overlay_tunnel_geneve_port validation of %v: got err=%v (%v), want err=%v",
					tc.input, gotErr, errs, tc.wantErr)
			}
		})
	}
}

// TestKubernetesClusterNodeAgentNamespaceValidation checks the plan-time
// validation on overlay_tunnel_node_agent_namespace, which mirrors the
// controller: a DNS-1123 label of at most 63 characters.
func TestKubernetesClusterNodeAgentNamespaceValidation(t *testing.T) {
	validate := resourceAviatrixKubernetesCluster().Schema["overlay_tunnel_node_agent_namespace"].ValidateFunc
	if validate == nil {
		t.Fatal("overlay_tunnel_node_agent_namespace should have a ValidateFunc")
	}

	tests := []struct {
		name    string
		input   any
		wantErr bool
	}{
		{name: "default namespace", input: "avx-system", wantErr: false},
		{name: "single character", input: "a", wantErr: false},
		{name: "digits", input: "0a9", wantErr: false},
		{name: "63 characters", input: strings.Repeat("a", 63), wantErr: false},
		{name: "64 characters rejected", input: strings.Repeat("a", 64), wantErr: true},
		{name: "uppercase rejected", input: "Avx-System", wantErr: true},
		{name: "leading hyphen rejected", input: "-avx", wantErr: true},
		{name: "trailing hyphen rejected", input: "avx-", wantErr: true},
		{name: "dot rejected", input: "avx.system", wantErr: true},
		{name: "empty rejected", input: "", wantErr: true},
		{name: "non-string rejected", input: 10, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := validate(tc.input, "overlay_tunnel_node_agent_namespace")
			gotErr := len(errs) > 0
			if gotErr != tc.wantErr {
				t.Fatalf("overlay_tunnel_node_agent_namespace validation of %v: got err=%v (%v), want err=%v",
					tc.input, gotErr, errs, tc.wantErr)
			}
		})
	}
}

// TestKubernetesClusterSkipCidrValidation checks the plan-time validation on
// overlay_tunnel_skip_cidrs entries, which mirrors the controller: IPv4 only,
// host bits allowed, and a bare address is a /32.
func TestKubernetesClusterSkipCidrValidation(t *testing.T) {
	elem, ok := resourceAviatrixKubernetesCluster().Schema["overlay_tunnel_skip_cidrs"].Elem.(*schema.Schema)
	if !ok || elem.ValidateFunc == nil {
		t.Fatal("overlay_tunnel_skip_cidrs entries should have a ValidateFunc")
	}

	tests := []struct {
		name    string
		input   any
		wantErr bool
	}{
		{name: "ipv4 cidr", input: "10.96.0.0/12", wantErr: false},
		{name: "host bits allowed", input: "10.96.0.1/12", wantErr: false},
		{name: "bare ipv4 address", input: "169.254.169.254", wantErr: false},
		{name: "ipv6 cidr rejected", input: "2001:db8::/32", wantErr: true},
		{name: "ipv6 address rejected", input: "2001:db8::1", wantErr: true},
		{name: "ipv4-mapped ipv6 rejected", input: "::ffff:10.0.0.1", wantErr: true},
		{name: "prefix out of range rejected", input: "10.0.0.0/33", wantErr: true},
		{name: "not a cidr rejected", input: "not-a-cidr", wantErr: true},
		{name: "empty rejected", input: "", wantErr: true},
		{name: "non-string rejected", input: 10, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := elem.ValidateFunc(tc.input, "overlay_tunnel_skip_cidrs.0")
			gotErr := len(errs) > 0
			if gotErr != tc.wantErr {
				t.Fatalf("overlay_tunnel_skip_cidrs validation of %v: got err=%v (%v), want err=%v",
					tc.input, gotErr, errs, tc.wantErr)
			}
		})
	}
}

// TestOverlayTunnelExcludedNamespaces pins the three states
// overlay_tunnel_excluded_namespaces can be in, because the request encoding has
// to keep them apart: the controller reads an absent list as "apply the
// kube-system default" and an empty one as "exclude nothing".
//
// It drives the decision directly with cty values rather than through a
// ResourceData, because schema.TestResourceDataRaw leaves the raw config null --
// which is also the case this asserts is handled rather than panicking, since
// go-cty's GetAttr does panic on a null object.
func TestOverlayTunnelExcludedNamespaces(t *testing.T) {
	objectType := cty.Object(map[string]cty.Type{
		excludedNamespacesKey: cty.List(cty.String),
	})
	withAttr := func(v cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{excludedNamespacesKey: v})
	}

	tests := []struct {
		name       string
		rawConfig  cty.Value
		configured []string
		want       *[]string
	}{
		{
			name:      "no configuration at all is not sent",
			rawConfig: cty.NullVal(objectType),
			want:      nil,
		},
		{
			name:      "attribute omitted leaves the controller default in place",
			rawConfig: withAttr(cty.NullVal(cty.List(cty.String))),
			want:      nil,
		},
		{
			name:      "empty list asks for no exclusions",
			rawConfig: withAttr(cty.ListValEmpty(cty.String)),
			want:      &[]string{},
		},
		{
			name:       "populated list is sent verbatim and in order",
			rawConfig:  withAttr(cty.ListVal([]cty.Value{cty.StringVal("kube-system")})),
			configured: []string{"kube-system", "monitoring"},
			want:       &[]string{"kube-system", "monitoring"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := overlayTunnelExcludedNamespaces(tt.rawConfig, tt.configured)
			switch {
			case tt.want == nil && got != nil:
				t.Fatalf("want the field omitted, got %v", *got)
			case tt.want != nil && got == nil:
				t.Fatalf("want %v, got the field omitted", *tt.want)
			case tt.want != nil && !slices.Equal(*tt.want, *got):
				t.Fatalf("want %v, got %v", *tt.want, *got)
			}
		})
	}
}
