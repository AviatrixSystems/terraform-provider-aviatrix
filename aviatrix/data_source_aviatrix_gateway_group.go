package aviatrix

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"aviatrix.com/terraform-provider-aviatrix/goaviatrix"
)

func dataSourceAviatrixGatewayGroup() *schema.Resource {
	return &schema.Resource{
		ReadWithoutTimeout: dataSourceAviatrixGatewayGroupRead,

		Schema: map[string]*schema.Schema{
			"group_uuid": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"group_uuid", "group_name"},
				Description:  "UUID of the gateway group.",
			},
			"group_name": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"group_uuid", "group_name"},
				Description:  "Name of the gateway group.",
			},
			"primary_gw_name": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Name of the group's current primary gateway. Empty if the group has no instances.",
			},
			"gw_uuid_list": {
				Type:        schema.TypeSet,
				Computed:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "List of gateway UUIDs in the group.",
			},
			"gw_type": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Gateway type of the group.",
			},
			"cloud_type": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "Type of cloud service provider.",
			},
			"account_name": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Name of the Cloud-Account in Aviatrix controller.",
			},
			"vpc_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "VPC-ID/VNet-Name of cloud provider or Site-ID for edge providers.",
			},
			"vendor_name": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Vendor name.",
			},
		},
	}
}

func dataSourceAviatrixGatewayGroupRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := mustClient(meta)

	var (
		group *goaviatrix.GatewayGroup
		err   error
	)
	if groupUUID := getString(d, "group_uuid"); groupUUID != "" {
		group, err = client.GetGatewayGroup(ctx, groupUUID)
	} else {
		group, err = client.GetGatewayGroupByName(ctx, getString(d, "group_name"))
	}
	if errors.Is(err, goaviatrix.ErrNotFound) {
		return diag.Errorf("gateway group not found")
	}
	if err != nil {
		return diag.Errorf("failed to get gateway group: %s", err)
	}

	mustSet(d, "group_uuid", group.GroupUUID)
	mustSet(d, "group_name", group.GroupName)
	mustSet(d, "primary_gw_name", group.PrimaryGatewayName)
	mustSet(d, "gw_uuid_list", group.GwUUIDList)
	mustSet(d, "gw_type", group.GwType)
	mustSet(d, "cloud_type", group.CloudType)
	mustSet(d, "account_name", group.AccountName)
	mustSet(d, "vpc_id", group.VpcID)
	mustSet(d, "vendor_name", group.VendorName)

	d.SetId(group.GroupUUID)
	return nil
}
