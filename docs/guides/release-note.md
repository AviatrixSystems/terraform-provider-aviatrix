---
layout: "aviatrix"
page_title: "Release Note"
description: |-
  The Aviatrix provider Release Note
---

# Aviatrix Provider: Release Note

## 10.0.30
### Notes:
- Supported Controller version: **10.0.30**

### Bug Fixes:
| Issue | Description |
| :--- | :--- |
| AVX-36730 | Fixed the HA gateway of **`aviatrix_spoke_ha_gateway`** not being resized when the primary gateway is resized and the HA `gw_size` is not set. The plan showed no change and the HA gateway kept the old size. It now follows the primary gateway's size. |
| AVX-67843 | Fixed **`aviatrix_vpc`** not detecting an Azure FireNet subnet that was deleted directly in Azure. The next `terraform plan` now shows the removed subnet in `subnets`, `private_subnets` and `public_subnets`. |
| AVX-82054 | Fixed **`aviatrix_transit_gateway_peering`** failing at `terraform apply` with `AVXERR-TRANSIT-0320` (`invalid option over_private_network`) when `enable_peering_over_private_network` was set between two CSP transit gateways. Private peering between CSP transit gateways is now requested in the form the Controller accepts, so the peering is created. |
| AVX-86099 | Fixed **`aviatrix_dcf_ruleset`** and **`aviatrix_dcf_policy_group`** missing changes made outside Terraform. `attach_to` and `system_resource` are now read from the Controller, and resources deleted outside Terraform are dropped from state instead of failing the refresh. Imported rulesets, or rulesets changed outside Terraform, may show a one-time `attach_to` diff. |
