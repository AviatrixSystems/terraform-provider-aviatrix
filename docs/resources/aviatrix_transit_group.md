---
subcategory: "Multi-Cloud Transit"
layout: "aviatrix"
page_title: "Aviatrix: aviatrix_transit_group"
description: |-
  Creates and manages Aviatrix transit gateway groups
---

# aviatrix_transit_group

The **aviatrix_transit_group** resource allows the creation and management of Aviatrix transit gateway groups.

~> **NOTE:** This resource is available as of provider version R3.0+ and requires controller version 7.0+.

## What is Gateway Group

The Gateway Group feature allows for better horizontal scaling by moving from the "primary + HA" gateway-pair model to support a gateway grouping, represented by a "primary + N number of HA gateways". The Gateway Group feature allows users to create N number of HA gateways under a primary gateway.

For more information, see the [Introduction to Gateway Group](../guides/introduction_to_gateway_group.html) guide.

## Example Usage

```hcl
# Create an Aviatrix AWS Transit Group
resource "aviatrix_transit_group" "test_transit_group_aws" {
  group_name          = "my-transit-group"
  cloud_type          = 1
  account_name        = "my-aws-account"
  gw_type             = "transit"
  group_instance_size = "t3.medium"
  vpc_id              = "vpc-abcd1234"
  vpc_region          = "us-west-1"
}
```

```hcl
# Create an Aviatrix AWS Transit Group
resource "aviatrix_transit_group" "test_transit_group_bgp" {
  group_name          = "my-transit-group-bgp"
  cloud_type          = 1
  account_name        = "my-aws-account"
  gw_type             = "transit"
  group_instance_size = "t3.medium"
  vpc_id              = "vpc-abcd1234"
  vpc_region          = "us-west-1"

  local_as_number        = "65001"
  prepend_as_path        = ["65001", "65001"]
  bgp_polling_time       = 30
  bgp_hold_time          = 120
  enable_bgp_ecmp        = true
}
```

```hcl
# Create an Aviatrix GCP Transit Group
resource "aviatrix_transit_group" "test_transit_group_gcp" {
  group_name          = "my-gcp-transit-group"
  cloud_type          = 4
  account_name        = "my-gcp-account"
  gw_type             = "transit"
  group_instance_size = "n1-standard-1"
  vpc_id              = "gcp-vpc-name~-~project-id"
  vpc_region          = "us-west1-b"
}
```

```hcl
# Create an Aviatrix Azure Transit Group
resource "aviatrix_transit_group" "test_transit_group_azure" {
  group_name          = "my-azure-transit-group"
  cloud_type          = 8
  account_name        = "my-azure-account"
  gw_type             = "transit"
  group_instance_size = "Standard_B2ms"
  vpc_id              = "vnet_name:rg_name:resource_guid"
  vpc_region          = "West US"
}
```

```hcl
# Create an Aviatrix Azure Transit Group with private route table configured
resource "aviatrix_transit_group" "test_transit_group_azure" {
  group_name                 = "my-azure-transit-group"
  cloud_type                 = 8
  account_name               = "my-azure-account"
  gw_type                   = "transit"
  group_instance_size        = "Standard_B2ms"
  vpc_id                     = "vnet_name:rg_name:resource_guid"
  vpc_region                 = "West US"
  private_route_table_config = [
    "Foo_VNet_RTB_1:Bar_RG",
    "Foo_VNet_RTB_2:Bar_RG",
  ]
}
```

```hcl
# Create an Aviatrix Transit Group with advanced features
resource "aviatrix_transit_group" "test_transit_group_advanced" {
  group_name          = "my-transit-group-advanced"
  cloud_type          = 1
  account_name        = "my-aws-account"
  gw_type             = "transit"
  group_instance_size = "t3.medium"
  vpc_id              = "vpc-abcd1234"
  vpc_region          = "us-west-1"

  # Transit-specific features
  enable_connected_transit      = true
  enable_segmentation           = true
  enable_advertise_transit_cidr = true

  # BGP Configuration
  local_as_number         = "65001"
  prepend_as_path         = ["65001", "65001"]
  enable_preserve_as_path = true

  # BGP Timers
  bgp_polling_time                    = 30
  bgp_neighbor_status_polling_time    = 3
  bgp_hold_time                       = 120

  # BGP Communities
  bgp_send_communities   = true
  bgp_accept_communities = true

  # Active-Standby
  enable_active_standby            = true
  enable_active_standby_preemptive = false

  # Feature Flags
  enable_nat                          = true
  enable_jumbo_frame                  = true
  enable_gro_gso                      = true
  enable_ipv6                         = false
  enable_vpc_dns_server               = true

  # Smart Gateway (needs the underlay mesh)
  enable_route_resolver = true

  # Learned CIDR Approval
  enable_learned_cidrs_approval = true
  learned_cidrs_approval_mode   = "gateway"
  approved_learned_cidrs        = ["192.168.1.0/24"]
}
```

## Argument Reference

The following arguments are supported:

### Required

* `group_name` - (Required) Name of the gateway group.
* `cloud_type` - (Required) Type of cloud service provider. Valid values: 1 (AWS), 4 (GCP), 8 (Azure), 16 (OCI), 32 (AzureGov), 256 (AWSGov), 1024 (AWSChina), 2048 (AzureChina), 8192 (Alibaba Cloud), 16384 (AWSTop Secret), 32768 (AWSSecret).
* `gw_type` - (Required) Gateway type for the group. Valid values: "TRANSIT", "EDGETRANSIT", "STANDALONE". Case-insensitive.
* `group_instance_size` - (Required) Instance size for gateways in the group. Example: "t3.medium" (AWS), "n1-standard-1" (GCP), "Standard_B2ms" (Azure).
* `vpc_id` - (Required) VPC-ID/VNet-Name of cloud provider.
  * AWS/AWSGov/AWSChina: VPC ID (e.g., "vpc-abcd1234")
  * GCP: VPC name and project ID separated by "~-~" (e.g., "vpc-name~-~project-id")
  * Azure/AzureGov/AzureChina: VNet name, resource group, and resource GUID separated by ":" (e.g., "vnet_name:rg_name:resource_guid")
* `account_name` - (Required) Name of the Cloud-Account in Aviatrix controller.
* `vpc_region` - (Required) VPC region for CSP deployments. Optional for edge deployments (gw_type = "EDGETRANSIT").

### Optional - Feature Flags

* `enable_nat` - (Optional) Enable NAT (aka single_ip_snat). Valid values: true, false. Default: false.
* `enable_jumbo_frame` - (Optional) Enable jumbo frame support. Valid values: true, false. Default: true.
* `enable_ipv6` - (Optional) Enable IPv6. Only valid for AWS and Azure. Valid values: true, false. Default: false.
* `enable_route_resolver` - (Optional) Enable the Smart Gateway route resolver on this group. Unset keeps the controller's value. Requires the underlay mesh from [`aviatrix_smart_gateway_fabric`](aviatrix_smart_gateway_fabric.md). The controller sets the resolver only on a group that has a gateway, so `true` on a new group takes effect on the next apply after its first instance exists; the first apply shows a warning.
* `enable_gro_gso` - (Optional) Enable GRO/GSO. Valid values: true, false. Default: true.
* `enable_vpc_dns_server` - (Optional) Enable VPC DNS Server. Valid values: true, false. Default: false.
* `enable_s2c_rx_balancing` - (Optional) Enable S2C receive balancing. Valid values: true, false. Default: false.
* `private_network` - (Optional) Deploy gateways without a public IP. Gateways reach the controller via the subnet's existing egress path. AWS and Azure only. Valid values: true, false. Default: false. **Note:** Changing this forces a new resource to be created.

### Optional - Transit-Specific Features

* `enable_hybrid_connection` - (Optional) Enable hybrid connection (TGW connection readiness). Valid values: true, false. Default: false.
* `enable_connected_transit` - (Optional) Enable connected transit. Valid values: true, false. Default: false.
* `enable_firenet` - (Optional) Enable FireNet on this group. FireNet is the Aviatrix firewall-network solution that steers traffic through a dedicated firewall VPC/VNet of third-party next-generation firewall (NGFW) instances for inspection; the gateways in this group act as the FireNet gateways that forward traffic to and from those firewalls. This is a group-level setting and applies to every gateway in the group. Cannot be enabled together with `enable_transit_firenet`. Editing is not supported in AWS China (1024) and Azure China (2048). Valid values: true, false. Default: false.
* `enable_transit_firenet` - (Optional) Enable Transit FireNet on this group. Transit FireNet inspects traffic through firewall instances deployed alongside the transit gateways themselves, so both east-west (VPC/VNet-to-VPC/VNet) and north-south (to/from on-prem and the internet) traffic transiting the group is sent to the firewalls without a separate firewall VPC/VNet. This is a group-level setting and applies to every gateway in the group. Only supported in AWS (1), GCP (4), Azure (8), OCI (16), AzureGov (32), AWSGov (256), AWS China (1024) and Azure China (2048). Cannot be enabled together with `enable_firenet`. Editing is not supported in GCP (4), Azure (8), AzureGov (32) and Azure China (2048). On GCP, set `lan_vpc_id` and `lan_private_subnet` on the corresponding `aviatrix_transit_instance` when this is enabled. Valid values: true, false. Default: false.
* `enable_egress_transit_firenet` - (Optional) Enable Egress Transit FireNet on this group, which sends internet-bound traffic from attached spokes through the Transit FireNet firewalls and disables east-west inspection. This is a group-level setting; if set while the group has no gateways, it is applied when the primary gateway launches. Requires `enable_transit_firenet` to be true and `enable_connected_transit` to be false. Valid values: true, false. Default: false.
* `enable_advertise_transit_cidr` - (Optional) Enable advertise transit CIDR. Valid values: true, false. Default: false.
* `customized_spoke_vpc_routes` - (Optional) A set of comma-separated CIDRs to be customized for the spoke VPC routes. When configured, it replaces all learned routes in the VPC routing tables (including RFC1918 and non-RFC1918 CIDRs) for all spoke gateways attached to this transit group. Can be set on an empty group; it is applied to gateways as they are launched into the group.
* `enable_transit_summarize_cidr_to_tgw` - (Optional) Enable transit summarize CIDR to TGW. Valid values: true, false. Default: false.
* `enable_multi_tier_transit` - (Optional) Enable multi-tier transit. Valid values: true, false. Default: false.
* `enable_segmentation` - (Optional) Enable segmentation (LAN segmentation). Valid values: true, false. Default: false.
* `enable_gateway_load_balancer` - (Optional) Enable FireNet interfaces with AWS Gateway Load Balancer (GWLB), which distributes traffic across the firewall instances instead of using the gateway's native FireNet interfaces. Only valid when `enable_firenet` or `enable_transit_firenet` is set to true and only supported on AWS (1). Valid values: true, false. Default: false.

### Optional - Azure Specific

* `private_route_table_config` - (Optional) Set of Azure route table selectors to treat as private route tables for the transit group VNet. Each entry in the list is in the format of "<route_table_name>:<resource_group_name>" (for example: "Foo_VNet_RTB_1:Bar_RG"). Only applicable for Azure (8), AzureGov (32) and AzureChina (2048). This attribute is computed: if not specified in the Terraform configuration, the existing value configured in the backend system is preserved and used.

### Optional - BGP Configuration


* `local_as_number` - (Optional) BGP local AS number.
* `prepend_as_path` - (Optional) List of AS numbers to prepend to the AS_Path field. Valid only when `local_as_number` is set. Example: ["65001", "65001"].
* `enable_preserve_as_path` - (Optional) Preserve AS path when advertising manual summary CIDRs. Valid values: true, false. Default: false.
* `enable_bgp_ecmp` - (Optional) Enable BGP ECMP. Valid values: true, false. Default: false.
* `enable_bgp_over_lan` - (Optional) Enable BGP over LAN on every gateway in this group. Every gateway in a BGP over LAN Azure transit group must have the same BGP over LAN interfaces, so this is a group-level setting: if set while the group has no gateways, the primary gateway launches with it and later gateways copy it. Only valid for Azure (8), AzureGov (32) and AzureChina (2048). Requires `bgp_lan_interfaces_count`. Cannot be disabled once enabled. Valid values: true, false. Default: false.
* `bgp_lan_interfaces_count` - (Optional) Number of BGP over LAN interfaces on every gateway in this group. Requires `enable_bgp_over_lan`. Can only be increased; an increase is applied to each gateway in turn, and each gateway is briefly drained while its interfaces are added.

### Optional - BGP Timers

* `bgp_polling_time` - (Optional) BGP route polling time in seconds. Valid values: 10-50. Default: 50.
* `bgp_neighbor_status_polling_time` - (Optional) BGP neighbor status polling time in seconds. Valid values: 1-10. Default: 5.
* `bgp_hold_time` - (Optional) BGP hold time in seconds. Valid values: 12-360. Default: 180.

### Optional - BGP Communities

* `bgp_send_communities` - (Optional) Send BGP communities. Valid values: true, false. Default: false.
* `bgp_accept_communities` - (Optional) Accept BGP communities. Valid values: true, false. Default: false.

### Optional - Learned CIDR Approval

* `enable_learned_cidrs_approval` - (Optional) Enable learned CIDR approval. Valid values: true, false. Default: false.
* `learned_cidrs_approval_mode` - (Optional) Learned CIDRs approval mode. Valid values: "gateway", "connection". Default: "gateway". With "connection", `enable_learned_cidrs_approval` must be false; enable approval per connection with `conn_learned_cidrs_approval` on `aviatrix_external_connection` instead.
* `approved_learned_cidrs` - (Optional) Set of approved learned CIDRs. Valid only when `enable_learned_cidrs_approval` is true. Example: ["10.1.0.0/16", "10.2.0.0/16"].

### Optional - Active-Standby

* `enable_active_standby` - (Optional) Enable Active-Standby mode. Valid values: true, false. Default: false.
* `enable_active_standby_preemptive` - (Optional) Enable Active-Standby Preemptive mode. Valid only when `enable_active_standby` is true. Valid values: true, false. Default: false.

### Optional - GCP Specific

* `enable_global_vpc` - (Optional) Enable global VPC. Valid values: true, false. Default: false.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `group_uuid` - Gateway group UUID.
* `gw_uuid_list` - List of gateway UUIDs in the group.
* `primary_gw_name` - Name of the group's current primary gateway. Empty until the group has an instance; updated on refresh. To use it in the same apply that creates the instances, read it from the `aviatrix_gateway_group` data source instead.
* `vpc_uuid` - VPC UUID.
* `vendor_name` - Cloud vendor name (e.g., "AWS", "GCP", "Azure").
* `explicitly_created` - Indicates if the group was explicitly created.

## Import

**transit_group** can be imported using the `group_uuid`, e.g.

```
$ terraform import aviatrix_transit_group.test <group_uuid>
```

## Notes

* The `group_name` is used to identify the gateway group and must be unique within the controller.
* The `bgp_polling_time`, `bgp_neighbor_status_polling_time`, and `bgp_hold_time` fields will default to their respective values (50, 5, and 180 seconds) when the API returns 0.
* The `learned_cidrs_approval_mode` will default to "gateway" when the API returns an empty string.
* Active-Standby Preemptive mode can only be enabled when Active-Standby mode is already enabled.
* Transit groups support additional features compared to spoke groups, including connected transit, segmentation, and advertise transit CIDR.
