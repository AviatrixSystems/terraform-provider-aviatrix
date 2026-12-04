---
subcategory: "Multi-Cloud Transit"
layout: "aviatrix"
page_title: "Aviatrix: aviatrix_gateway_group"
description: |-
  Gets an Aviatrix transit or spoke gateway group's details.
---

# aviatrix_gateway_group

The **aviatrix_gateway_group** data source provides details about a gateway group created with `aviatrix_transit_group` or `aviatrix_spoke_group`, including the group's current primary gateway.

## Example Usage

```hcl
# Look up the primary after the group's instances exist, then attach an
# external device connection to it.
data "aviatrix_gateway_group" "transit" {
  group_uuid = aviatrix_transit_group.transit.group_uuid

  depends_on = [
    aviatrix_transit_instance.primary,
    aviatrix_transit_instance.ha,
  ]
}

resource "aviatrix_transit_external_device_conn" "conn" {
  vpc_id            = aviatrix_transit_group.transit.vpc_id
  gw_name           = data.aviatrix_gateway_group.transit.primary_gw_name
  connection_name   = "my_conn"
  connection_type   = "bgp"
  bgp_local_as_num  = "123"
  bgp_remote_as_num = "345"
  remote_gateway_ip = "172.12.13.14"
}
```

## Argument Reference

Exactly one of the following arguments must be set:

* `group_uuid` - (Optional) UUID of the gateway group.
* `group_name` - (Optional) Name of the gateway group.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `primary_gw_name` - Name of the group's current primary gateway. Empty if the group has no instances.
* `gw_uuid_list` - List of gateway UUIDs in the group.
* `gw_type` - Gateway type of the group.
* `cloud_type` - Type of cloud service provider.
* `account_name` - Name of the Cloud-Account in Aviatrix controller.
* `vpc_id` - VPC-ID/VNet-Name of cloud provider or Site-ID for edge providers.
* `vendor_name` - Vendor name.

-> **NOTE:** Use `depends_on` on the group's instances so the primary is read after they are created. The `primary_gw_name` attribute on `aviatrix_transit_group` / `aviatrix_spoke_group` is only populated on the next refresh after instances are added.
