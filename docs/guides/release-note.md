---
layout: "aviatrix"
page_title: "Release Note"
description: |-
  The Aviatrix provider Release Note
---

# Aviatrix Provider: Release Note

## 10.2.0
### Notes:
- Supported Controller version: **10.2.0**
- Added guidance (AVX-85608) on the usage of the **`aviatrix_transit_gateway`** and **`aviatrix_spoke_gateway`** resources. See the resource pages for more details.

### Enhancements:
| Enhancement | Description |
| :--- | :--- |
| AVX-73168 | Added the **`aviatrix_spoke_group_transparent_inspection`** resource to enable transparent inspection for AWS spoke groups. The `dcf-egress` value of `egress_type` is in preview in 10.2. While this resource exists for a spoke group, it manages SNAT, so `enable_nat` on **`aviatrix_spoke_group`** is ignored and changing it from `true` to `false` is rejected. |
| AVX-74161 | Added Smart Gateway support, which works at three levels. Each level can only be applied when the level above it is enabled. To enable it controller-wide, add the `smart_gateway` feature with the **`aviatrix_config_feature`** resource. The new **`aviatrix_smart_gateway_fabric`** resource manages the underlay mesh across every eligible gateway group at once. `enable_route_resolver` turns the route resolver on or off for a single gateway (**`aviatrix_transit_gateway`**, **`aviatrix_spoke_gateway`**) or gateway group (**`aviatrix_transit_group`**, **`aviatrix_spoke_group`**). |
| AVX-76875 | **`aviatrix_web_group`** and its data source can now match an external domain feed by SNI with `external_sni` and the optional `ext_args` in `match_expressions`. |
| AVX-79028 | `enable_symmetric_routing` on **`aviatrix_spoke_group`** is now supported for Azure spoke groups. It was previously accepted only for AWS. |
| AVX-79473 | Added the **`aviatrix_external_connection`** resource, which allows you to create tunnels or connections to more than two gateways that are part of a transit gateway group (AWS and Azure), beyond the two gateways that **`aviatrix_transit_external_device_conn`** can connect to. In this release it supports BGP over LAN connections only. |
| AVX-80135 | **`aviatrix_smart_group`** and the **`aviatrix_smart_groups`** data source can now match on Kubernetes namespace labels, using `k8s_namespace_tags` in `match_expressions`. |
| AVX-80617 | **`aviatrix_aws_tgw_peering`** can now peer two TGWs in the same region. Creating the peering does not run segmentation checks. Connecting segmented, FireNet or inspected network domains across the peering is refused when you connect them. |
| AVX-80618 | **`aviatrix_aws_tgw_peering`** can now peer an Aviatrix-managed TGW with a TGW that the Controller does not manage. Set `peer_tgw_id`, `peer_account_id` and `peer_region`; `tgw_name2` is then a label for that TGW. The peer's AWS account must be onboarded on the Controller. |
| AVX-80621 | Added `remote_cidrs` to **`aviatrix_aws_tgw_peering`**, listing the CIDRs behind a TGW that the Controller does not manage (requires `peer_tgw_id`). It can be changed in place. |
| AVX-80622 | Added `appliance_mode` to **`aviatrix_aws_tgw_vpc_attachment`** to enable AWS appliance mode when the VPC is attached. Not supported in an Aviatrix Firewall Domain. |
| AVX-81082 | `gateway_tunnel_enabled` on **`aviatrix_kubernetes_cluster`** now requires the `k8s_gateway_tunnel` Controller feature to be enabled, for example with **`aviatrix_config_feature`**, which now accepts `k8s_gateway_tunnel` as a `feature_name`. |
| AVX-81378 | Added the computed attributes `arm_spoke_lb_frontend_ip`, `arm_spoke_lb_subnet_id`, `arm_spoke_lb_gw_rtb_id` and `arm_spoke_lb_subnet_managed_by_aviatrix` to **`aviatrix_transit_gateway`** and its data source, exposing Azure native spoke load balancer details. Added the computed `all_vpc_route_tables` to **`aviatrix_azure_spoke_native_peering`**. |
| AVX-81390 | Added `extended_zone` to **`aviatrix_spoke_gateway`**, **`aviatrix_spoke_ha_gateway`**, **`aviatrix_transit_gateway`** and **`aviatrix_firewall_instance`**, and `extended_zone` and `ha_extended_zone` to the spoke and transit gateway data sources, for Azure extended zone deployments. |
| AVX-81538 | **`aviatrix_smart_group`** and the **`aviatrix_smart_groups`** data source can now match private endpoints. Use `type = "vpc_endpoint"` with `service_name` and `service_region` (AWS) or `resource_group` (Azure). |
| AVX-81815 | Gateway custom tags are now also applied to the volumes, network interfaces, security groups or NSGs, and public IPs created for the gateway (AWS and Azure). Existing gateways are not retagged on upgrade; re-apply your configuration to retag them. `tags` on **`aviatrix_gateway`**, **`aviatrix_spoke_gateway`**, **`aviatrix_transit_gateway`**, **`aviatrix_spoke_instance`** and **`aviatrix_transit_instance`** is now read from the tags recorded on the Controller, so tags added directly in the cloud no longer appear in state. |
| AVX-81842 | **`aviatrix_spoke_external_device_conn`** and **`aviatrix_transit_external_device_conn`** now allow editing the following attributes without recreating the connection: `remote_gateway_ip`, `bgp_remote_as_num`, `pre_shared_key`, `local_tunnel_cidr`, `remote_tunnel_cidr` and their `backup_*` variants. This applies to BGP over IPsec connections. Added `bgp_admin_shutdown` to shut down BGP for the whole connection. |
| AVX-82012 | Added `enable_encrypt_volume` and optional `customer_managed_keys` to **`aviatrix_transit_instance`** for EBS volume encryption on AWS. Encryption cannot be disabled once enabled. |
| AVX-82199 | Added the **`aviatrix_dcf_http_filter`** resource and data source, and `http_filters` on the rules of **`aviatrix_dcf_ruleset`** and **`aviatrix_distributed_firewalling_policy_list`**, to match DCF traffic by HTTP header. |
| AVX-83156 | **`aviatrix_smart_group`** and the **`aviatrix_smart_groups`** data source can now match serverless workloads of a given kind with `serverless_kind`, for `type = "serverless"`. |
| AVX-83324 | Added `enable_symmetric_routing` to **`aviatrix_spoke_gateway`** for AWS and Azure. |
| AVX-83549 | Changing `enable_ikev2` from `false` to `true` on an IPsec **`aviatrix_spoke_external_device_conn`** or **`aviatrix_transit_external_device_conn`** is now applied in place. Changing it from `true` to `false` still replaces the connection. |
| AVX-84160 | Added DCF policy scopes, with the **`aviatrix_dcf_policy_scope`** and **`aviatrix_dcf_root_policy_scope`** resources and the **`aviatrix_dcf_policy_scope`** data source. **`aviatrix_dcf_ruleset`** and **`aviatrix_dcf_policy_group`** now accept an optional `scope_config` block. |
| AVX-84417 | `firenet_gw_name` on **`aviatrix_firewall_instance`** can now be omitted when launching a firewall for Azure FireNet with horizontal scaling. |
| AVX-84537 | Added `tls_log_fields_extension` to **`aviatrix_dcf_tls_profile`** and its data source, to choose which TLS fields are included in logs (for example `TLS_CLIENT_SNI`, `TLS_CLIENT_JA4_FINGERPRINT` or `TLS_LOG_FIELDS_ALL`). If it is omitted, no fields are included. |
| AVX-84597 | Added `enable_egress_transit_firenet` to **`aviatrix_transit_group`**. It requires `enable_transit_firenet = true` and `enable_connected_transit = false`. |
| AVX-84599 | Added `enable_bgp_over_lan` and `bgp_lan_interfaces_count` to **`aviatrix_transit_group`** and **`aviatrix_spoke_group`** for Azure BGP over LAN. `bgp_lan_interfaces_count` on **`aviatrix_transit_instance`** and **`aviatrix_spoke_instance`** is deprecated; set it on the group instead. |
| AVX-84607 | `zone` on **`aviatrix_transit_instance`** is now optional for Azure. Omit it to deploy the instance into an availability set. |

### Deprecations:
| Issue | Description |
| :--- | :--- |
| AVX-32589 | `route_tables` on **`aviatrix_spoke_transit_attachment`** is deprecated. Set `route_tables` on **`aviatrix_spoke_gateway`** or **`aviatrix_spoke_group`** instead. |
| AVX-73745 | Removed the legacy DCF resources **`aviatrix_distributed_firewalling_origin_cert_enforcement_config`** and **`aviatrix_distributed_firewalling_proxy_ca_config`**. Use **`aviatrix_dcf_mitm_ca`** with **`aviatrix_dcf_mitm_ca_selection`**, and `certificate_validation` on **`aviatrix_dcf_tls_profile`**, instead. |
| AVX-78299 | Removed the **`aviatrix_proxy_config`** resource. |
| AVX-80940 | `intra_cluster_inspection_enabled` on **`aviatrix_kubernetes_cluster`** is deprecated and no longer has any effect. Use the read-only `intra_cluster_inspection_active` instead. |
| AVX-81859 | `public_subnet_filtering_guard_duty_enforced` on **`aviatrix_gateway`** and its data source is deprecated, and its default changed from `true` to `false`. The Controller no longer programs GuardDuty rules into public subnet filtering gateways, and setting the attribute to `true` is rejected. Remove it from configurations. |

### Bug Fixes:
| Issue | Description |
| :--- | :--- |
| AVX-36730 | Fixed the HA gateway of **`aviatrix_spoke_ha_gateway`** not being resized when the primary gateway is resized and the HA `gw_size` is not set. The plan showed no change and the HA gateway kept the old size. It now follows the primary gateway's size. |
| AVX-67843 | Fixed **`aviatrix_vpc`** not detecting an Azure FireNet subnet that was deleted directly in Azure. The next `terraform plan` now shows the removed subnet in `subnets`, `private_subnets` and `public_subnets`. |
| AVX-72673 | Fixed **`aviatrix_transit_gateway_peering`** failing at `terraform apply` with `AVXERR-TRANSIT-0320` (`invalid option insane_mode`) for peerings between two CSP transit gateways. `insane_mode` is no longer sent for CSP-to-CSP peerings, and is still sent when either side is an edge gateway. `insane_mode` now forces replacement when changed. |
| AVX-80024 | Fixed **`aviatrix_spoke_transit_attachment`** being destroyed and recreated when `spoke_gw_name` or `transit_gw_name` switches between a gateway name and the name of its group. The change is now applied in place. A change to a different gateway still forces replacement. |
| AVX-81778 | Fixed `zone` not being read back after importing **`aviatrix_spoke_instance`**, which made the first `terraform plan` propose a destructive replacement because `zone` is ForceNew. |
| AVX-81779 | Fixed a permanent diff on `tunnel_detection_time` for HA instances of **`aviatrix_spoke_instance`** and **`aviatrix_transit_instance`**, which read back `0`. The value is now read from the instance itself. |
| AVX-81791 | Fixed updating `group_instance_size` on a non-empty **`aviatrix_spoke_group`** or **`aviatrix_transit_group`** rebooting a live gateway with a diff that never resolved. The resize is now sent only for empty groups, and state is synced from a live member. For groups with gateways, set `gw_size` on the instance resources. |
| AVX-82054 | Fixed **`aviatrix_transit_gateway_peering`** failing at `terraform apply` with `AVXERR-TRANSIT-0320` (`invalid option over_private_network`) when `enable_peering_over_private_network` was set between two CSP transit gateways. Private peering between CSP transit gateways is now requested in the form the Controller accepts, so the peering is created. |
| AVX-82135 | Fixed creating an HA **`aviatrix_transit_instance`** for Edge as Transit failing with `AVXERR-TRANSIT-0024`, because the backup link configuration (`peer_backup_logical_ifname`) was not sent. |
| AVX-82151 | Fixed **`aviatrix_dcf_ruleset`** showing a permanent diff in `terraform plan` because the rule hash did not normalize `watch` and `enforcement`, which the Controller normalizes on create. |
| AVX-82583 | Fixed **`aviatrix_aws_tgw_peering_domain_conn`** failing with `Provider produced inconsistent result after apply` when both route domains were created in the same apply. |
| AVX-83481 | Fixed **`aviatrix_transit_gateway_peering`** and **`aviatrix_spoke_transit_attachment`** being unable to clear a route filter. Setting the filter to `[]` now removes it on the Controller. |
| AVX-84374 | Fixed a spurious `terraform plan` diff on `rx_queue_size` for edge resources such as **`aviatrix_edge_megaport`**, **`aviatrix_edge_equinix`**, **`aviatrix_edge_neo`**, **`aviatrix_edge_platform`** and **`aviatrix_edge_zededa`**, when the Controller reports a value that the configuration does not set. `rx_queue_size` is now computed. |
| AVX-84580 | Fixed **`aviatrix_transit_instance`** and **`aviatrix_spoke_instance`** on Azure groups reporting the group primary's `bgp_lan_ip_list` and `azure_bgp_lan_ip_list` for every instance, which made external connections pinned to those IPs fail with `AVXERR-TRANSIT-0159`. Each instance now reports its own. |
| AVX-84606 | Fixed moving an Azure native spoke to a different transit silently dropping its network domain association. Changing `transit_gateway_name` on **`aviatrix_segmentation_network_domain_association`** is no longer ignored, and now replaces the association for transit-scoped attachments (ARMSPOKE, ARMVNG, SITE2CLOUD, TGWDOMAIN and EDGEVLAN). Spoke gateways still ignore the change. |
| AVX-84674 | **`aviatrix_transit_external_device_conn`** with a gateway group now fails with a clear error (`AVXERR-TRANSIT-0361`) when `gw_name` is not the group's current primary, instead of the misleading `AVXERR-TRANSIT-0023 HA gateway ... does not exist`. Use the group's current primary instance name as `gw_name`. |
| AVX-84893 | Fixed reordering the policies of **`aviatrix_distributed_firewalling_policy_list`** that use `watch` and no `enforcement`, which moved the enforcement state with the list position instead of the policy. Each policy now keeps its own state: an explicit `enforcement` wins, otherwise `watch` maps to `MONITOR` or `ENFORCE`, and the default is `ENFORCE`. |
| AVX-84981 | Fixed `learned_cidrs_approval_mode` and `bgp_send_communities` on **`aviatrix_transit_group`** not being applied on create or update. `enable_learned_cidrs_approval` is now rejected unless `learned_cidrs_approval_mode` is `gateway`; in `connection` mode, set `conn_learned_cidrs_approval` on each connection. |
| AVX-85098 | Fixed **`aviatrix_dcf_ruleset`** panicking at plan time when a rule name is not yet known. |
| AVX-86099 | Fixed **`aviatrix_dcf_ruleset`** and **`aviatrix_dcf_policy_group`** missing changes made outside Terraform. `attach_to` and `system_resource` are now read from the Controller, and resources deleted outside Terraform are dropped from state instead of failing the refresh. Imported rulesets, or rulesets changed outside Terraform, may show a one-time `attach_to` diff. |
