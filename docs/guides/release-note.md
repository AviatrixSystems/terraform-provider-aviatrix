---
layout: "aviatrix"
page_title: "Release Note"
description: |-
  The Aviatrix provider Release Note
---

# Aviatrix Provider: Release Note

## 11.0.0
### Notes:
- Supported Controller version: **11.0.0**

### Breaking Changes:
| Change | Description |
| :--- | :--- |
| AVX-85500 | Removed the `aviatrix_qos_class`, `aviatrix_qos_policy_list`, `aviatrix_sla_class`, `aviatrix_link_hierarchy` and `aviatrix_traffic_classifier` resources. These Edge QoS and policy-based routing (IPSLA) features never reached GA, and their Controller APIs were removed in 7.2. Remove these resources from your configuration and run `terraform state rm` on any remaining instances before upgrading. |

## 10.2.0
### Notes:
- Supported Controller version: **10.2.0**

### Enhancements:
| Enhancement | Description |
| :--- | :--- |
| AVX-80617 | `aviatrix_aws_tgw_peering` can now peer two TGWs in the same region. No configuration change is needed; the Controller used to refuse same-region peering. |
| AVX-80618 | `aviatrix_aws_tgw_peering` can now peer an Aviatrix-managed TGW with a TGW that the Controller does not manage. Set `peer_tgw_id`, `peer_account_id` and `peer_region`; `tgw_name2` is then a label for that TGW. The peer's AWS account must be onboarded on the Controller. |
| AVX-80621 | Added `remote_cidrs` to `aviatrix_aws_tgw_peering`, for a peering with a TGW that the Controller does not manage. It lists the CIDRs behind that TGW; network domains connected to `peering_<tgw_name2>` route them through the peering. It can be changed in place, and Export writes it. |
| AVX-80622 | Added `appliance_mode` to `aviatrix_aws_tgw_vpc_attachment`. It enables appliance mode when the VPC is attached, and changing it replaces the attachment. It is not supported in an Aviatrix Firewall Domain. |

## 10.1.0
### Notes:
- Supported Controller version: **10.1.0**

### Breaking Changes:
| Change | Description |
| :--- | :--- |
| AVX-78304 | The `single_az_ha` default for the `aviatrix_gateway` resource changed from `false` to `true` to match the Controller's behavior of enabling Single-AZ HA on every new gateway. Configurations that relied on the old `false` default without setting `single_az_ha` explicitly will now create gateways with Single-AZ HA enabled. To preserve the previous behavior, set `single_az_ha = false` explicitly. |

### Bug Fixes:
| Issue | Description |
| :--- | :--- |
| AVX-78304 | Fixed a perpetual `terraform plan` diff (`single_az_ha = true -> false`) on `aviatrix_gateway` resources that did not set `single_az_ha` explicitly. The schema default now matches the Controller default. |
| AVX-78064 | Fixed `aviatrix_transit_external_device_conn`, `aviatrix_spoke_external_device_conn`, and `aviatrix_edge_spoke_external_device_conn` being read back as HA-enabled when configured as a single non-HA connection with comma-separated multi-tunnel values (`remote_gateway_ip`, `local_tunnel_cidr`, `remote_tunnel_cidr`). On edge-as-transit gateways this caused a spurious destroy/recreate on the second `terraform plan`. |
| AVX-78638 | Fixed `aviatrix_transit_group` becoming permanently unreadable after a failed `aviatrix_transit_instance` creation. The instance-launch rollback no longer deletes the group's backing VPC object while the group still references it, so the group is no longer left with a dangling reference. The provider Read also now treats a "VPC not found" error as a missing resource and marks the group for recreation, allowing automatic recovery on the next `terraform apply`. |
| AVX-78640 | Fixed `enable_transit_firenet = true` on `aviatrix_transit_group` failing at `terraform apply` (`[AVXERR-TRANSIT-0121] <group-name> is not primary gateway`) when the group was created before any gateway existed. FireNet (`enable_transit_firenet`, `enable_firenet`, `enable_gateway_load_balancer`) is managed at the group level on `aviatrix_transit_group` — it applies to every gateway in the group, and the Controller applies the group's desired state when the primary instance launches. The corresponding cloud-type and dependency validations are enforced on `aviatrix_transit_group`. |
| GitHub 2482 | Fixed a perpetual `terraform plan` diff (`+ number_of_retries = 0`, `+ retry_interval = 300`) on imported `aviatrix_edge_spoke_external_device_conn` resources. Both attributes are provider-side create-retry knobs that the Controller does not store, so the import now seeds them with their schema defaults instead of leaving them out of the state. |

## 9.1.0
### Notes:
- Supported Controller version: **9.1.0**

### Enhancements:
| Enhancement | Description |
| :--- | :--- |
| AVX-xxxx | Added the yyyy |

### Bug Fixes:
| Issue | Description |
| :--- | :--- |
| AVX-xxxx | Fixed an issue yyyy |
