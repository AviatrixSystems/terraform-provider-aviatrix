---
layout: "aviatrix"
page_title: "Release Note"
description: |-
  The Aviatrix provider Release Note
---

# Aviatrix Provider: Release Note

## 10.1.30
### Notes:
- Supported Controller version: **10.1.30**

### Enhancements:
| Enhancement | Description |
| :--- | :--- |
| AVX-82012 | Added `enable_encrypt_volume` and optional `customer_managed_keys` to **`aviatrix_transit_instance`** for EBS volume encryption on AWS. Encryption cannot be disabled once enabled. |
| AVX-84599 | Added `enable_bgp_over_lan` and `bgp_lan_interfaces_count` to **`aviatrix_transit_group`** and **`aviatrix_spoke_group`** for Azure BGP over LAN. `bgp_lan_interfaces_count` on **`aviatrix_transit_instance`** and **`aviatrix_spoke_instance`** is deprecated; set it on the group instead. |
| AVX-84607 | `zone` on **`aviatrix_transit_instance`** is now optional for Azure. Omit it to deploy the instance into an availability set. |

### Deprecations:
| Issue | Description |
| :--- | :--- |
| AVX-81859 | `public_subnet_filtering_guard_duty_enforced` on **`aviatrix_gateway`** and its data source is deprecated, and its default changed from `true` to `false`. The Controller no longer programs GuardDuty rules into public subnet filtering gateways, and setting the attribute to `true` is rejected. Remove it from configurations. |

### Bug Fixes:
| Issue | Description |
| :--- | :--- |
| AVX-36730 | Fixed the HA gateway of **`aviatrix_spoke_ha_gateway`** not being resized when the primary gateway is resized and the HA `gw_size` is not set. The plan showed no change and the HA gateway kept the old size. It now follows the primary gateway's size. |
| AVX-67843 | Fixed **`aviatrix_vpc`** not detecting an Azure FireNet subnet that was deleted directly in Azure. The next `terraform plan` now shows the removed subnet in `subnets`, `private_subnets` and `public_subnets`. |
| AVX-81778 | Fixed `zone` not being read back after importing **`aviatrix_spoke_instance`**, which made the first `terraform plan` propose a destructive replacement because `zone` is ForceNew. |
| AVX-81779 | Fixed a permanent diff on `tunnel_detection_time` for HA instances of **`aviatrix_spoke_instance`** and **`aviatrix_transit_instance`**, which read back `0`. The value is now read from the instance itself. |
| AVX-81791 | Fixed updating `group_instance_size` on a non-empty **`aviatrix_spoke_group`** or **`aviatrix_transit_group`** rebooting a live gateway with a diff that never resolved. The resize is now sent only for empty groups, and state is synced from a live member. For groups with gateways, set `gw_size` on the instance resources. |
| AVX-82054 | Fixed **`aviatrix_transit_gateway_peering`** failing at `terraform apply` with `AVXERR-TRANSIT-0320` (`invalid option over_private_network`) when `enable_peering_over_private_network` was set between two CSP transit gateways. Private peering between CSP transit gateways is now requested in the form the Controller accepts, so the peering is created. |
| AVX-82135 | Fixed creating an HA **`aviatrix_transit_instance`** for Edge as Transit failing with `AVXERR-TRANSIT-0024`, because the backup link configuration (`peer_backup_logical_ifname`) was not sent. |
| AVX-82583 | Fixed **`aviatrix_aws_tgw_peering_domain_conn`** failing with `Provider produced inconsistent result after apply` when both route domains were created in the same apply. |
| AVX-84606 | Fixed moving an Azure native spoke to a different transit silently dropping its network domain association. Changing `transit_gateway_name` on **`aviatrix_segmentation_network_domain_association`** is no longer ignored, and now replaces the association for transit-scoped attachments (ARMSPOKE, ARMVNG, SITE2CLOUD, TGWDOMAIN and EDGEVLAN). Spoke gateways still ignore the change. |
| AVX-84674 | **`aviatrix_transit_external_device_conn`** with a gateway group now fails with a clear error (`AVXERR-TRANSIT-0361`) when `gw_name` is not the group's current primary, instead of the misleading `AVXERR-TRANSIT-0023 HA gateway ... does not exist`. Use the group's current primary instance name as `gw_name`. |
| AVX-84893 | Fixed reordering the policies of **`aviatrix_distributed_firewalling_policy_list`** that use `watch` and no `enforcement`, which moved the enforcement state with the list position instead of the policy. Each policy now keeps its own state: an explicit `enforcement` wins, otherwise `watch` maps to `MONITOR` or `ENFORCE`, and the default is `ENFORCE`. |
| AVX-84981 | Fixed `learned_cidrs_approval_mode` and `bgp_send_communities` on **`aviatrix_transit_group`** not being applied on create or update. `enable_learned_cidrs_approval` is now rejected unless `learned_cidrs_approval_mode` is `gateway`; in `connection` mode, set `conn_learned_cidrs_approval` on each connection. |
| AVX-85098 | Fixed **`aviatrix_dcf_ruleset`** panicking at plan time when a rule name is not yet known. |
| AVX-86099 | Fixed **`aviatrix_dcf_ruleset`** and **`aviatrix_dcf_policy_group`** missing changes made outside Terraform. `attach_to` and `system_resource` are now read from the Controller, and resources deleted outside Terraform are dropped from state instead of failing the refresh. Imported rulesets, or rulesets changed outside Terraform, may show a one-time `attach_to` diff. |
