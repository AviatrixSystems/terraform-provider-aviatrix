---
subcategory: "Multi-Cloud Transit"
layout: "aviatrix"
page_title: "Aviatrix: aviatrix_transit_external_device_conn"
description: |-
  Creates and manages Aviatrix transit external device connections
---

# aviatrix_transit_external_device_conn

The **aviatrix_transit_external_device_conn** resource creates and manages the connection between the Aviatrix transit gateway and an External Device for purposes of Transit Network.

For more information on this feature, please see documentation [here](https://docs.aviatrix.com/HowTos/transitgw_external.html).

## Example Usage

```hcl
# Create an Aviatrix Transit External Device Connection
resource "aviatrix_transit_external_device_conn" "test" {
  vpc_id            = "vpc-abcd1234"
  connection_name   = "my_conn"
  gw_name           = "transitGw"
  connection_type   = "bgp"
  bgp_local_as_num  = "123"
  bgp_remote_as_num = "345"
  remote_gateway_ip = "172.12.13.14"
}
```
```hcl
# Create a bgp/GRE Aviatrix Transit External Device Connection with jumbo frame enabled and ha enabled
resource "aviatrix_transit_external_device_conn" "test" {
  vpc_id                    = "vpc-abcd1234"
  connection_name           = "my_conn"
  gw_name                   = aviatrix_transit_gateway.test.gw_name
  connection_type           = "bgp"
  tunnel_protocol           = "GRE"
  bgp_local_as_num          = "123"
  bgp_remote_as_num         = "345"
  remote_gateway_ip         = aviatrix_transit_gateway.test1.private_ip
  direct_connect            = true
  ha_enabled                = true
  local_tunnel_cidr         = "169.254.29.2/30,169.254.30.2/30"
  remote_tunnel_cidr        = "169.254.29.1/30,169.254.30.1/30"
  backup_local_tunnel_cidr  = "169.254.39.2/30,169.254.40.2/30"
  backup_remote_tunnel_cidr = "169.254.39.1/30,169.254.40.1/30"
  backup_bgp_remote_as_num  = "65002"
  backup_remote_gateway_ip  = aviatrix_transit_gateway.test1.ha_private_ip
  backup_direct_connect     = true
  enable_edge_segmentation  = false

  depends_on = [
    aviatrix_aws_peer.test
  ]
}
```
```hcl
# Create an Aviatrix Transit External Device Connection with Connection AS Path Prepend set
resource "aviatrix_transit_external_device_conn" "test" {
  vpc_id            = "vpc-abcd1234"
  connection_name   = "my_conn"
  gw_name           = "transitGw"
  connection_type   = "bgp"
  bgp_local_as_num  = "123"
  bgp_remote_as_num = "345"
  remote_gateway_ip = "172.12.13.14"
  prepend_as_path   = [
    "123",
    "123"
  ]
}
```
```hcl
# Create a BGP over LAN Aviatrix Transit External Device Connection with an Azure Transit Gateway
resource "aviatrix_transit_external_device_conn" "ex-conn" {
  vpc_id            = aviatrix_transit_gateway.transit-gateway.vpc_id
  connection_name   = "my_conn"
  gw_name           = aviatrix_transit_gateway.transit-gateway.gw_name
  connection_type   = "bgp"
  tunnel_protocol   = "LAN"
  bgp_local_as_num  = "123"
  bgp_remote_as_num = "345"
  remote_lan_ip     = "172.12.13.14"
  local_lan_ip      = "172.12.13.15"
  remote_vpc_name   = "vnet-name:resource-group-name:subscription-id"
}
```
```hcl
# Create a BGP over LAN Aviatrix HA Transit External Device Connection with an Azure Transit Gateway
resource "aviatrix_transit_external_device_conn" "ex-conn" {
  vpc_id                   = aviatrix_transit_gateway.transit-gateway.vpc_id
  connection_name          = "my_conn"
  gw_name                  = aviatrix_transit_gateway.transit-gateway.gw_name
  connection_type          = "bgp"
  tunnel_protocol          = "LAN"
  bgp_local_as_num         = "123"
  bgp_remote_as_num        = "345"
  remote_lan_ip            = "172.12.13.14"
  local_lan_ip             = "172.12.13.15"
  remote_vpc_name          = "vnet-name:resource-group-name:subscription-id"
  ha_enabled               = true
  backup_bgp_remote_as_num = "678"
  backup_remote_lan_ip     = "172.12.13.16"
  backup_local_lan_ip      = "172.12.13.17"
}
```
```hcl
# Create a BGP BFD over IPSEC tunnel Aviatrix Transit External Device Connection
resource "aviatrix_transit_external_device_conn" "ex-conn" {
  vpc_id                   = aviatrix_transit_gateway.transit-gateway.vpc_id
  connection_name          = "my_conn"
  gw_name                  = aviatrix_transit_gateway.transit-gateway.gw_name
  connection_type          = "bgp"
  tunnel_protocol          = "IPsec"
  bgp_local_as_num         = "123"
  bgp_remote_as_num        = "345"
  remote_gateway_ip        = "3.19.43.179"
  pre_shared_key = "psk12"
  enable_bfd = true
  bgp_bfd {
    transmit_interval = 400
    receive_interval = 400
    multiplier = 3
  }
}
```
```hcl
# Create a BGP over LAN Aviatrix Transit External Device Connection with BGP Communities
resource "aviatrix_transit_external_device_conn" "conn-1" {
  vpc_id                                    = aviatrix_spoke_gateway.spoke-gateway.vpc_id
  connection_name                           = "my_conn"
  gw_name                                   = aviatrix_spoke_gateway.spoke-gateway.gw_name
  connection_bgp_send_communities           = "444:444 111:111"
  connection_bgp_send_communities_additive  = true
  connection_bgp_send_communities_block     = false
  backup_bgp_remote_as_num                  = "123"
  remote_lan_ip                             = "172.12.13.14"
  backup_remote_lan_ip                      = "172.12.13.16"
  bgp_local_as_num                          = "456"
  bgp_remote_as_num                         = "789"
  ha_enabled                                = true
  tunnel_protocol                           = "LAN"
}
```
```hcl
# Create an Aviatrix Spoke External Device Connection with IPv6
resource "aviatrix_spoke_external_device_conn" "test" {
  vpc_id            = "vpc-abcd1234"
  connection_name   = "my_conn"
  gw_name           = "TransitGW"
  connection_type   = "bgp"
  bgp_local_as_num  = "123"
  bgp_remote_as_num = "345"
  remote_gateway_ip = "172.12.13.14"
  enable_ipv6 = true
  external_device_ipv6 = "2100:1f1c:1c6:c704:3b17:884f:2343:7aef"
}
```

## Argument Reference

The following arguments are supported:

~> **NOTE:** `remote_gateway_ip`, `bgp_remote_as_num`, `pre_shared_key`, `local_tunnel_cidr`, `remote_tunnel_cidr` and their `backup_*` counterparts can be changed in place, without recreating the connection, when `connection_type` = 'bgp' and `tunnel_protocol` = 'IPsec'. On a 'static' connection, or over 'LAN' or 'GRE', changing any of them still forces the connection to be replaced. Requires Controller version 10.1+. A few things to be aware of:

* Changing any of these re-establishes the affected tunnel, so the BGP session over it goes down and comes back up. Only the tunnels whose values changed are touched.
* An edit can change a tunnel's values but cannot add or remove tunnels, so the number of comma-separated values must stay the same.
* Write the tunnel CIDRs the way the Controller reports them, including the `/30`. A configuration that omits the prefix length produces a diff that never clears, because the Controller stores the prefixed form and Terraform compares the strings.
* On a connection where both tunnels share one pre-shared key, or one remote gateway IP, changing it for either tunnel changes it for both. `pre_shared_key` is never read back from the Controller, so Terraform cannot detect this and the value in your configuration for the other tunnel may no longer match the device.
* Because `pre_shared_key` is never read back, an apply that fails part way through a key change leaves Terraform recording the new key for every tunnel while the Controller still holds the old one on the tunnels it did not reach. The next plan is empty even though the connection is diverged. If an apply that changes a key fails, set the keys again or replace the connection.
* Moving an address onto a tunnel while another tunnel still holds it is refused — a swap, or a partial move such as `A,B` to `B,C`. Each value is edited into the tunnel that holds the old value at the same position, one request at a time, so part way through the apply two tunnels would hold that address. An apply interrupted there leaves a connection whose tunnels can no longer be told apart by address, which blocks every later edit of that side. Change the addresses one at a time, or replace the connection.
* Clearing one of these attributes is not an edit the Controller supports. To go back to a Controller-generated `pre_shared_key`, or to remove a value, replace the connection.
* Setting `bgp_admin_shutdown` in the same apply is sequenced around these edits: a shutdown is applied before them, and a shutdown being lifted is applied after them, so the session is down while the tunnel is re-addressed or re-keyed.

### Required

-> **NOTE:** As of Controller version 6.5+/provider version R2.20+, the `vpc_id` for Gateways in Azure should be in the format "<vnet-name>:<rg-name>:<resource-guid>".

~> As of Provider version R2.21.2+, the `vpc_id` of an OCI VCN has been changed from its name to its OCID.
* `vpc_id` - (Required) VPC ID of the Aviatrix transit gateway. For GCP BGP over LAN connection, it is in the format of "vpc_name~-~project_name".
* `connection_name` - (Optional) Transit external device connection name. Required when 'enable_edge_underlay' is false, must set to empty when 'enable_edge_underlay' is true
* `gw_name` - (Required) Aviatrix transit gateway name. For a gateway group created with `aviatrix_transit_group` or `aviatrix_spoke_group`, this must be the name of the group's current primary instance; reference it with `data.aviatrix_gateway_group.<name>.primary_gw_name`. The controller uses the group's second instance as the HA side, configured by the `backup_*` arguments. The group name matches the primary's name only until the primary changes, for example when the original primary instance is deleted and another member is promoted. Edge BGP over LAN connections are the exception: they can name a non-primary member.
* `remote_gateway_ip` - (Optional) Remote gateway IP. Required when `tunnel_protocol` != 'LAN'.
* `connection_type` - (Required) Connection type. Valid values: 'bgp', 'static'. Default value: 'bgp'.

~> **NOTE:** To create a BGP over LAN connection with an Azure Transit Gateway, the Transit Gateway must have its `enable_bgp_over_lan` attribute set to true.

* `tunnel_protocol` - (Optional) Tunnel protocol, only valid with `connection_type` = 'bgp'. Valid values: 'IPsec', 'GRE' or 'LAN'. Default value: 'IPsec'. Case insensitive. Available as of provider version R2.18+.
* `bgp_local_as_num` - (Optional) BGP local ASN (Autonomous System Number). Integer between 1-4294967294. Required for 'bgp' connection.
* `bgp_remote_as_num` - (Optional) BGP remote ASN (Autonomous System Number). Integer between 1-4294967294. Required for 'bgp' connection.
* `enable_bgp_multihop` - (Optional) Whether to enable multihop on a BFD connection. Valid values: true, false. Default: true.
* `bgp_admin_shutdown` - (Optional) Administratively shut down the BGP neighbors of this connection while leaving the IPsec tunnels up. Valid values: true, false. Only supported when `connection_type` = 'bgp' and `tunnel_protocol` = 'IPsec'. Requires Controller version 10.1+. Omitting this attribute leaves the BGP admin state as the Controller reports it, so a connection shut down outside Terraform stays shut down; set it to `false` explicitly to bring the neighbors up. It cannot be set when the connection is created over 'LAN' or 'GRE', or when `connection_type` = 'static' - that is rejected at plan time.
* `remote_subnet` - (Optional) Remote CIDRs joined as a string with ','. Required for a 'static' type connection.
* `local_subnet` - (Optional) Local CIDRs joined as a string with ','. Optional config when proxy ID is enabled.
* `proxy_id_enabled` - (Optional) Enable proxy ID for transit external device connection. Valid values: true, false. Default: false. When enabled, local and remote CIDRs are used to configure precise traffic-selectors for static route based S2C connections.

~> **Note:** The format for `remote_vpc_name` was changed in provider version R2.20/Controller version 6.5 or later. For Controller version 6.5 or later, it must be in the format "<vnet-name>:<resource-group-name>:<subscription-id>". For Controller version 6.4 or earlier, it must be in the format "<vnet-name>:<resource-group-name>".

* `remote_vpc_name` - (Optional) Name of the remote VPC for a LAN BGP connection with an Azure Transit Gateway. Required when `connection_type` = 'bgp' and `tunnel_protocol` = 'LAN' with an Azure transit gateway. Must be in the format "<vnet-name>:<resource-group-name>:<subscription-id>". Available as of provider version R2.18+.

### HA
* `ha_enabled` - (Optional) Set as true if there are two external devices.
* `backup_remote_gateway_ip ` - (Optional) Backup remote gateway IP. Required if HA enabled.
* `backup_bgp_remote_as_num` - (Optional) Backup BGP remote ASN (Autonomous System Number). Integer between 1-4294967294. Required if HA enabled for 'bgp' connection.
* `backup_pre_shared_key` - (Optional) Backup Pre-Shared Key.
* `backup_local_tunnel_cidr` - (Optional) Source CIDR for the tunnel from the backup Aviatrix transit gateway.
* `backup_remote_tunnel_cidr` - (Optional) Destination CIDR for the tunnel to the backup external device.
* `backup_direct_connect` - (Optional) Backup direct connect for backup external device.

### Custom Algorithms
* `custom_algorithms` - (Optional) Switch to enable custom/non-default algorithms for IPSec Authentication/Encryption. Valid values: true, false. **NOTE: Please see notes [here](#custom_algorithms-1) for more information.**
* `phase_1_authentication` - (Optional) Phase one Authentication. Valid values: 'SHA-1', 'SHA-256', 'SHA-384' and 'SHA-512'. Default value: 'SHA-256'.
* `phase_2_authentication` - (Optional) Phase two Authentication. Valid values: 'NO-AUTH', 'HMAC-SHA-1', 'HMAC-SHA-256', 'HMAC-SHA-384' and 'HMAC-SHA-512'. Default value: 'HMAC-SHA-256'.
* `phase_1_dh_groups` - (Optional) Phase one DH Groups. Valid values: '1', '2', '5', '14', '15', '16', '17', '18', '19', '20' and '21'. Default value: '14'.
* `phase_2_dh_groups` - (Optional) Phase two DH Groups. Valid values: '1', '2', '5', '14', '15', '16', '17', '18', '19', '20' and '21'. Default value: '14'.
* `phase_1_encryption` - (Optional) Phase one Encryption. Valid values: "3DES", "AES-128-CBC", "AES-192-CBC", "AES-256-CBC", "AES-128-GCM-64", "AES-128-GCM-96", "AES-128-GCM-128", "AES-256-GCM-64", "AES-256-GCM-96", and "AES-256-GCM-128". Default value: "AES-256-CBC".
* `phase_2_encryption` - (Optional) Phase two Encryption. Valid values: "3DES", "AES-128-CBC", "AES-192-CBC", "AES-256-CBC", "AES-128-GCM-64", "AES-128-GCM-96", "AES-128-GCM-128", "AES-256-GCM-64", "AES-256-GCM-96", "AES-256-GCM-128" and "NULL-ENCR". Default value: "AES-256-CBC".

### BGP over LAN (Available as of provider version R2.18+)

~> **NOTE:** BGP over LAN attributes are only valid with `tunnel_protocol` = 'LAN'.

* `remote_lan_ip` - (Optional) Remote LAN IP. Required for BGP over LAN connection.
* `local_lan_ip` - (Optional) Local LAN IP. Required for GCP BGP over LAN connection.
* `backup_remote_lan_ip` - (Optional) Backup Remote LAN IP. Required for HA BGP over LAN connection.
* `backup_local_lan_ip` - (Optional) Backup Local LAN IP. Required for GCP HA BGP over LAN connection.
* `enable_bgp_lan_activemesh` - (Optional) Switch to enable BGP LAN ActiveMesh mode. Only valid for GCP and Azure with Remote Gateway HA enabled. Requires Azure Remote Gateway insane mode enabled. Valid values: true, false. Default: false. Available as of provider version R2.21+.
* `connection_bgp_send_communities` - (Optional) Extra BGP communities to send over this connection.
* `connection_bgp_send_communities_additive` - (Optional) Whether the BGP communities should be sent additively or as a replacement (true/false).
* `connection_bgp_send_communities_block` - (Optional) If set to true, block all BGP communities over this connection.

### BGP MD5 Authentication (Available as of provider version R2.21.1+)
~> **NOTE:** BGP MD5 Authentication is only valid with `connection_type` = 'bgp'.

* `bgp_md5_key` - (Optional) BGP MD5 Authentication Key. Example: 'avx01,avx02'. For BGP LAN ActiveMesh mode disabled, example: 'avx01'.
* `backup_bgp_md5_key` - (Optional) Backup BGP MD5 Authentication Key. Valid with HA enabled for connection. Example: 'avx03,avx04'. For BGP LAN ActiveMesh mode disabled, example: 'avx03'.

### BGP BFD over IPsec

~> **NOTE:** BGP BFD over IPsec attributes are only valid with `tunnel_protocol` = 'IPsec'.

* `enable_bfd` - (Optional) Required for BGP BFD over IPsec. Valid values: true, false. Default: false.
* `bgp_bfd` - (Optional) BGP BFD configuration applied to a BGP session. If config is no provided then default values are applied for the connection.
  * `transmit_interval` - (Optional) BFD transmit interval in ms. Valid values between 10 to 60000. Default: 300.
  * `receive_interval` - (Optional) BFD receive interval in ms. Valid values between 10 to 60000. Default: 300.
  * `multiplier` - (Optional) BFD detection multiplier. Valid values between 2 to 255. Default: 3.


### Misc.
* `direct_connect` - (Optional) Set true for private network infrastructure.
* `pre_shared_key` - (Optional) Pre-Shared Key.
* `local_tunnel_cidr` - (Optional) Source CIDR for the tunnel from the Aviatrix transit gateway.
* `remote_tunnel_cidr` - (Optional) Destination CIDR for the tunnel to the external device.
* `enable_edge_segmentation` - (Optional) Switch to allow this connection to communicate with a Network Domain via Connection Policy.
* `switch_to_ha_standby_gateway` - (Optional) Switch to HA Standby Transit Gateway connection. Only valid with Transit Gateway that has [Active-Standby Mode](https://docs.aviatrix.com/HowTos/transit_advanced.html#active-standby) enabled and for non-HA external device. Valid values: true, false. Default: false. Available in provider version R2.17.1+.
* `enable_learned_cidrs_approval` - (Optional) Enable learned CIDRs approval for the connection. Only valid with `connection_type` = 'bgp'. Requires the transit_gateway's `learned_cidrs_approval_mode` attribute be set to 'connection'. Valid values: true, false. Default value: false. Available as of provider version R2.18+.
* `approved_cidrs` - (Optional/Computed) Set of approved CIDRs. Requires `enable_learned_cidrs_approval` to be true. Type: Set(String).
* `enable_ikev2` - (Optional) Set as true to enable IKEv2 protocol. Changing it from false to true on an 'IPsec' connection, 'bgp' or 'static', moves every tunnel to IKEv2 in place: each tunnel re-negotiates its IKE SA, so the remote device must be switched to IKEv2 too. Requires Controller version 10.2+. Changing it from true to false, or over 'LAN' or 'GRE', still forces the connection to be replaced.
* `manual_bgp_advertised_cidrs` - (Optional) Configure manual BGP advertised CIDRs for this connection. Only valid with `connection_type`= 'bgp'. Available as of provider version R2.18+.
* `enable_event_triggered_ha` - (Optional) Enable Event Triggered HA. Default value: false. Valid values: true or false. Available as of provider version R2.19+.
* `enable_jumbo_frame` - (Optional) Enable Jumbo Frame for the transit external device connection. Only valid with 'GRE' tunnels under 'bgp' connection. Requires transit to be jumbo frame and insane mode enabled. Valid values: true, false. Default value: false. Available as of provider version R2.22.2+.
* `enable_ipv6` - (Optional) Enable IPv6 prefix learning over IPv4 neighbor. Only valid if gateway is IPv6 enabled. Changing this value will force recreation of the resource.
* `external_device_ipv6` - (Optional) Enable IPv6 prefix learning over IPv6 neighbor. Only valid if gateway is IPv6 enabled.
* `external_device_backup_ipv6` - (Optional) Enable IPv6 prefix learning over IPv6 neighbor for HA gateway. Only valid if gateway is IPv6 enabled.
* `remote_lan_ipv6_ip` - (Optional) Enable IPv6 prefix learning over IPv6 neighbor for BGP over LAN. Only valid if gateway is IPv6 enabled.
* `backup_remote_lan_ipv6_ip` - (Optional) Backup Remote LAN IPv6 address. Must be set when `enable_ipv6` is true and HA is enabled for BGP over LAN.

-> **NOTE:** If you are using/upgraded to Aviatrix Terraform Provider R3.1.0+, and a **transit_external_device_conn** resource was originally created with a provider version <R3.1.0 with "private_ip" for `phase1_local_identifier`, you must paste "phase1_local_identifier = 'private_ip'" into the corresponding **transit_external_device_conn** resource to avoid ‘terraform plan‘ from showing delta.

* `phase1_local_identifier` - (Optional) Phase 1 local identifier. By default, gateway’s public IP is configured as the Local Identifier. Available as of provider version R3.1.0+.
* `phase1_remote_identifier` - (Optional) List of phase 1 remote identifier of the IPsec tunnel. This can be configured as a list of any string, including empty string. Example: ["1.2.3.4"] when HA is disabled, ["1.2.3.4", "abcd"] when HA is enabled. Available as of provider version R2.19+.
* `prepend_as_path` - (Optional) Connection AS Path Prepend customized by specifying AS PATH for a BGP connection. Available as of provider version R2.19.2.

* `enable_edge_underlay` - (Optional) Enable BGP over WAN underlay. Valid values: true, false. Default value: false.
* `disable_activemesh` - (Optional) Switch to disable ActiveMesh mode. Only valid for Edge Transit gateway BGPoIPSec and BGPoGRE connections. Valid values: true, false. Default value: false.
* `tunnel_src_ip` - (Optional) Local WAN interface IP used for Tunnel Source IP. Required for Edge Transit gateway BGPoIPSec and BGPoGRE connections.


## Import

**transit_external_device_conn** can be imported using the `connection_name` and `vpc_id`, e.g.

```
$ terraform import aviatrix_transit_external_device_conn.test connection_name~vpc_id
```

## Notes
### custom_algorithms
If set to true, the six algorithm arguments cannot all be default value. If set to false, default values will be used for all six algorithm arguments.

### enable_jumbo_frame
If you are using/upgraded to Aviatrix Terraform Provider R2.22.2+, and a **transit_external_device_conn** resource was originally created with jumbo frame enabled and a provider version <R2.22.2, you must add `enable_jumbo_frame = true` in your `.tf` file, and do 'terraform refresh' to update and apply the attribute’s value (true) into the state file.
