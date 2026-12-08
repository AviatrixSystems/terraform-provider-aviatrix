---
subcategory: "Secured Networking"
layout: "aviatrix"
page_title: "Aviatrix: aviatrix_kubernetes_cluster"
description: |-
  Configures a Kubernetes cluster for building Aviatrix Smart Groups from applications running in Kubernetes.
---

# aviatrix_kubernetes_cluster

The **aviatrix_kubernetes_cluster** resource allows you to register a Kubernetes cluster at the controller.
This allows the controller to build Aviatrix Smart Groups from applications running in the Kubernetes cluster.
This resource is available as of provider version R3.2+.

## Example Usage


```hcl
# Register an EKS cluster so that the controller allows building Aviatrix Smart Groups from its workloads
resource "aviatrix_kubernetes_cluster" "eks_cluster" {
  cluster_id          = data.aws_eks_cluster.eks_cluster.arn
  use_csp_credentials = true
}

data "aws_eks_cluster" "eks_cluster" {
  name = "mycluster"
}
```

```hcl
# Register an AKS cluster so that the controller allows building Aviatrix Smart Groups from its workloads
resource "aviatrix_kubernetes_cluster" "aks_cluster" {
  cluster_id          = lower(data.azurerm_kubernetes_cluster.aks_cluster.id)
  use_csp_credentials = true
}

data "azurerm_kubernetes_cluster" "aks_cluster" {
  name                = "mycluster"
  resource_group_name = "my-example-resource-group"
}
```

```hcl
# Register an GKE cluster so that the controller allows building Aviatrix Smart Groups from its workloads
resource "aviatrix_kubernetes_cluster" "gke_cluster" {
  cluster_id          = data.google_container_cluster.gke_cluster.self_link
  use_csp_credentials = true
}

data "google_container_cluster" "gke_cluster" {
  name     = "mycluster"
  location = "us-central1"
}
```

```hcl
# Register a custom built cluster in AWS so that the controller allows building Aviatrix Smart Groups from its workloads
data "aws_vpc" "vpc" {
  tags = {
    Name = "spoke-east-2-vpc"
  }
}

data "aviatrix_account" "aws" {
  account_name = "aws"
}

resource "aviatrix_kubernetes_cluster" "my_cluster" {
  cluster_id = "my-cluster-id"

  kube_config = var.kubeconfig

  cluster_details {
    account_name           = data.aviatrix_account.aws.account_name
    account_id             = data.aviatrix_account.aws.aws_account_number
    name                   = "my_cluster"
    region                 = "us-east-2"
    vpc_id                 = data.aws_vpc.vpc.id
    is_publicly_accessible = true
    platform               = "kops"
    version                = "1.30"
    network_mode           = "FLAT"
    tags = {
      "type" = "prod"
    }
  }
}
```

```hcl
# Register a custom built cluster in Azure so that the controller allows building Aviatrix Smart Groups from its workloads
data "azurerm_virtual_network" "vnet" {
  name                = "testvnet"
  resource_group_name = "testresourcegroup"
}

data "aviatrix_account" "azure" {
  account_name = "Azure"
}

resource "aviatrix_kubernetes_cluster" "my_cluster" {
  cluster_id = "my-cluster-id"

  # Use the Aviatrix account's CSP credentials so the controller can
  # acquire EntraID tokens for the cluster's API server at request time.
  use_csp_credentials = true

  cluster_details {
    account_name           = data.aviatrix_account.azure.account_name
    account_id             = data.aviatrix_account.azure.arm_subscription_id
    name                   = "my_cluster"
    region                 = "eastus"
    vpc_id                 = data.azurerm_virtual_network.vnet.id
    is_publicly_accessible = true
    platform               = "kops"
    version                = "1.30"
    network_mode           = "OVERLAY"
    entra_id_authn         = true
    tags = {
      "type" = "prod"
    }
  }
}
```


## Argument Reference

The following arguments are supported:

### Required

* `cluster_id` - The ID of the Kubernetes cluster.

   If the cluster to be registered is an EKS cluster this should be the ARN of the EKS cluster.

   If the cluster to be registered is an AKS cluster this should be the full resource ID of the AKS cluster converted to lower case.

   If the cluster is a custom-built cluster this can be any unique identifier.

### Optional

* `kube_config` - (Optional) The kubeconfig file for the Kubernetes cluster. This is a sensitive value.
* `use_csp_credentials` - (Optional) Whether to use the CSP credentials for the Kubernetes cluster. Valid values: true, false. Default value: false.
* `gateway_tunnel_enabled` - (Optional) Whether to enable the gateway tunnel for the Kubernetes cluster. This is useful for clusters with private API servers that are reachable from a spoke gateway but not the controller. Requires the `k8s_gateway_tunnel` controller feature to be enabled, for example with an `aviatrix_config_feature` resource. Valid values: true, false. Default value: false.
* `intra_cluster_inspection_enabled` - (Optional, Deprecated) Has no effect and will be removed in a future release. Intra-cluster inspection is managed through the intra-cluster cluster list; read `intra_cluster_inspection_active` for the current state.
* `overlay_tunnel_enabled` - (Optional) Whether overlay tunnel is enabled for the Kubernetes cluster. When enabled, information about the cluster's overlay network (including its pod CIDR ranges) is pushed to the spoke gateways so they can preserve pod source IPs for DCF policy enforcement. Valid values: true, false. Default value: false.
* `pod_cidr_ranges_ipv4` - (Optional) List of pod CIDR ranges (IPv4) for the Kubernetes cluster. Set this at the top level for clusters managed by the CSP. For custom-built clusters, set it inside `cluster_details` instead. Do not set both.
* `overlay_tunnel_gateway_vip` - (Optional) Virtual IPv4 address that the cluster's worker nodes send overlay tunnel traffic to. The spoke gateways accept tunneled traffic addressed to it, so with HA gateways a failover follows the routes the controller already updates rather than requiring every worker node to be reconfigured. Defaults to the controller's default, `192.0.2.1`, when omitted: an address from TEST-NET-1 (RFC 5737), which no network uses, so it cannot collide with an address in the cluster's network. Set it only if the cluster needs another address. Only used when `overlay_tunnel_enabled` is true. Must be a valid IPv4 address.
* `overlay_tunnel_excluded_namespaces` - (Optional) List of namespaces whose pods are excluded from the overlay tunnel. The controller still reports those pods to the spoke gateways, marked so the gateways never tunnel traffic to them; leaving them out entirely would let a gateway learn a pod from traffic and tunnel its return path while the pod itself sends untunneled, which breaks the connection in one direction. This must match the node agent's `--exclude-namespaces`. Defaults to `kube-system` when omitted, which is the node agent's own default; set an empty list to exclude nothing. Only used when `overlay_tunnel_enabled` is true.
* `overlay_tunnel_geneve_port` - (Optional) UDP port on which the cluster's node agents accept overlay tunnel traffic. The spoke gateways send their tunnel traffic to the nodes on this port, but always receive on 6081 themselves. A port other than 6081 avoids a conflict on the nodes, such as with OVN-Kubernetes on OpenShift, which uses 6081 for its own tunnel. Defaults to 6081 when omitted. Only used when `overlay_tunnel_enabled` is true. Valid values: 1 to 65535.
* `overlay_tunnel_skip_cidrs` - (Optional) List of IPv4 CIDRs, like the cluster's service CIDR, that the cluster's pods reach without the overlay tunnel. A bare address is a /32. The node agents already skip the pod CIDRs and the CIDRs of the cluster's VPC, so those need not be listed. Removing the attribute clears the list. Only used when `overlay_tunnel_enabled` is true.
* `overlay_tunnel_node_agent_namespace` - (Optional) Namespace that the cluster's node agents run in, where the controller writes their configuration. Defaults to `avx-system` when omitted. Must be a valid Kubernetes namespace name.

* `cluster_details` - (Optional) If the cluster is not managed by the CSP, but created directly with tools like kops, information about the cluster itself have to be provided.
  For clusters managed by the CSP this should not be set.
  * `account_name` - (Required) The name of the Aviatrix account to use for the Kubernetes cluster.
  * `account_id` - (Required) The ID of the Aviatrix account to use for the Kubernetes cluster.
  * `name` - (Required) The name of the Kubernetes cluster.
  * `region` - (Required) The region of the Kubernetes cluster.
  * `vpc_id` - (Required) The ID of the VPC where the Kubernetes cluster is running.
    In AWS this usually starts with `vpc-`.
    In Azure this is a complete id like `/subscriptions/00000000-0000-0000-0000-00000000000/resourceGroups/testresourcegroup/providers/Microsoft.Network/virtualNetworks/testvnet`.
  * `is_publicly_accessible` - (Required) Whether the API server of Kubernetes cluster is publicly accessible over the internet. Valid values: true, false. Default value: false.
  * `platform` - (Required) The platform of the Kubernetes cluster.
     Any string is allowed.
     For your reference you can for example use "kops" or "kubeadm" depending on how the cluster was built.
  * `version` - (Required) The Kubernetes version of the cluster.
  * `network_mode` - (Required) The network mode of the Kubernetes cluster. Valid values: "FLAT", "OVERLAY".
  * `entra_id_authn` - (Optional) Whether the cluster authenticates clients via EntraID (Azure AD).
     Applicable to AKS clusters.
     This flag only takes effect when `use_csp_credentials` is set to `true`. Its behavior in combination with `use_csp_credentials` is:
     * `use_csp_credentials = true` and `entra_id_authn = true`: the controller uses the CSP credentials to acquire an EntraID token at request time and injects it into API server requests.
     * `use_csp_credentials = true` and `entra_id_authn = false`: the controller expects the AKS cluster to have **local accounts** enabled. In this mode Azure provides a long-lived TLS client certificate/key via the AKS API, and the controller uses that credential directly — no EntraID token is acquired.
     * `kube_config` is set instead of `use_csp_credentials`: the controller uses the credentials from the kubeconfig as-is and does not call EntraID, regardless of this flag.

     Valid values: true, false. Default value: false.
  * `project` - (Optional) If the cluster runs in GCP, the Project ID of the Kubernetes cluster.
     If the project is created with Terraform like below it would be `"test-project-id"`:
     ```hcl
     resource "google_project" "my_project" {
       name       = "Test Project"
       project_id = "test-project-id"
       org_id     = "1234567"
     }
     ```
  * `compartment` - (Optional) If the cluster runs in OCI, the Compartment ID of the Kubernetes cluster.
    If the compartment is created with Terraform like below it would be the result of evaluating `oci_identity_compartment.test_compartment.id`
    ```hcl
      resource "oci_identity_compartment" "test_compartment" {
          compartment_id = "ocid1.tenancy..."
          name           = "Test Compartment"
          description    = "Test Compartment"
      }
      ```
  * `pod_cidr_ranges_ipv4` - (Optional) List of pod CIDR ranges (IPv4) for the Kubernetes cluster. For custom-built clusters, set the pod CIDR ranges here rather than at the top level.
  * `tags` - (Optional) A map of tags to assign to the Kubernetes cluster.

## Attribute Reference

In addition to all arguments above, the following attribute is exported:

* `intra_cluster_inspection_active` - Whether intra-cluster (east-west) traffic inspection is orchestrated for the Kubernetes cluster. The controller sets it from the intra-cluster cluster list (`/microseg/intra-cluster`), which is managed outside this resource.
