---
layout: "aviatrix"
page_title: "Aviatrix R10.1.30 Feature Changelist"
description: |-
  The Aviatrix provider R10.1.30 Feature Changelist
---

# Aviatrix R10.1.30 Feature Changelist

## USAGE:
Tracks customer-impacting changes to Terraform environment (existing resources) for the R10.1.30 release.

-> **NOTE:** This changelist assumes that customers have an existing Terraform configuration and are planning to upgrade their Controller to 10.1.30.


## R10.1.30

### Resource Renaming
| Diff | Resource | New Resource Name | Action Required? |
|:----:|----------------|:-----------------:|----------------------------|
|-|-|-|-|

### Resource Deprecations

The following resources are removed:

| Resource | Action Required? |
|:--------------:|:--------------------------:|
|-|-|

### Attribute Deprecations

The following attributes are changed or removed:

| Diff | Resource | Attribute | Action Required? |
|:----:|----------------|:-----------------:|----------------------------|
| (default changed, deprecated) | aviatrix_gateway | public_subnet_filtering_guard_duty_enforced | **Yes**; the default changed from `true` to `false`, and setting the attribute to `true` is now rejected. Remove it from your configuration. |
| (deprecated) | aviatrix_transit_instance, aviatrix_spoke_instance | bgp_lan_interfaces_count | **Yes** (Azure BGP over LAN); set `enable_bgp_over_lan` and `bgp_lan_interfaces_count` on `aviatrix_transit_group` or `aviatrix_spoke_group` instead. On the group, BGP over LAN cannot be disabled. On a transit group the count can only be increased, and on a spoke group it can only be set while the group has no gateways. |
| (default removed) | aviatrix_transit_instance, aviatrix_spoke_instance | enable_bgp_over_lan | **Yes** (Azure BGP over LAN); the `false` default was removed and the value is now read from the Controller. Set it on the group instead. |
| (replacement) | aviatrix_segmentation_network_domain_association | transit_gateway_name | **Yes**; changing this attribute for a transit-scoped attachment (ARMSPOKE, ARMVNG, SITE2CLOUD, TGWDOMAIN, EDGEVLAN) now replaces the association. It was previously ignored. Plan changes accordingly. |
| (validation added) | aviatrix_transit_group | enable_learned_cidrs_approval | **Yes**; `terraform plan` now fails if this is `true` while `learned_cidrs_approval_mode` is not `gateway`. In `connection` mode, set `conn_learned_cidrs_approval` on each connection instead. |
