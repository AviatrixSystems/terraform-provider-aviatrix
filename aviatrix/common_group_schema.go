package aviatrix

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"aviatrix.com/terraform-provider-aviatrix/goaviatrix"
)

// GroupRequiredSchema returns the required schema attributes for group resources.
// These can be reused by other resources that share the same required fields.
func GroupRequiredSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"group_name": {
			Type:        schema.TypeString,
			Required:    true,
			ForceNew:    true,
			Description: "Name of the gateway group.",
		},
		"cloud_type": {
			Type:         schema.TypeInt,
			Required:     true,
			ForceNew:     true,
			Description:  "Type of cloud service provider.",
			ValidateFunc: validateCloudType,
		},
		"group_instance_size": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "Instance size for gateways in the group. Required for CSP gateways and other edge gateways. Not supported for Equinix or Megaport gateways.",
		},
		"vpc_id": {
			Type:             schema.TypeString,
			Required:         true,
			ForceNew:         true,
			Description:      "VPC-ID/VNet-Name of cloud provider or Site-ID for edge providers.",
			DiffSuppressFunc: DiffSuppressFuncGatewayVpcId,
		},
		"account_name": {
			Type:        schema.TypeString,
			Required:    true,
			ForceNew:    true,
			Description: "Name of the Cloud-Account in Aviatrix controller.",
		},
	}
}

// GroupOptionalSchema returns the optional schema attributes for group resources.
// These can be reused by other resources that share the same optional fields.
func GroupOptionalSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"private_network": {
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     false,
			ForceNew:    true,
			Description: "Deploy gateways in this group without a public IP. When enabled, gateways reach the controller via the subnet's existing egress path (NAT Gateway, centralized firewall, etc.). Only supported for AWS and Azure. Cannot be changed after group creation.",
		},
		"customized_spoke_vpc_routes": {
			Type:     schema.TypeSet,
			Optional: true,
			Elem: &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validateCIDR,
			},
			Description: "A list of comma-separated CIDRs to be customized for the spoke VPC routes.",
		},
		"vpc_region": {
			Type:        schema.TypeString,
			Optional:    true,
			ForceNew:    true,
			Description: "Region of cloud provider. Required for CSP.",
		},
		"private_route_table_config": {
			Type:        schema.TypeSet,
			Elem:        &schema.Schema{Type: schema.TypeString},
			Optional:    true,
			Computed:    true,
			Description: "Set of Azure route table selectors to treat as private route tables for the group VNet. Each entry is in the format \"<route_table_name>:<resource_group_name>\". Only applicable for Azure (8), AzureGov (32) and AzureChina (2048).",
		},
	}
}

// GroupComputedSchema returns the computed (read-only) schema attributes for group resources.
func GroupComputedSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"group_uuid": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Gateway group UUID.",
		},
		"gw_uuid_list": {
			Type:        schema.TypeSet,
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
			Description: "List of gateway UUIDs in the group.",
		},
		"primary_gw_name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Name of the group's current primary gateway. Empty until the group has an instance.",
		},
		"vpc_uuid": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "VPC UUID.",
		},
		"vendor_name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Vendor name.",
		},
		"explicitly_created": {
			Type:        schema.TypeBool,
			Computed:    true,
			Description: "Indicates if the group was explicitly created.",
		},
	}
}

// MergeSchemaMaps merges multiple schema maps into a single map.
// Panics if duplicate keys are found across maps, as this indicates a programming error.
func MergeSchemaMaps(schemaMaps ...map[string]*schema.Schema) map[string]*schema.Schema {
	result := make(map[string]*schema.Schema)
	for _, schemaMap := range schemaMaps {
		for k, v := range schemaMap {
			if _, exists := result[k]; exists {
				panic("duplicate schema key found: " + k)
			}
			result[k] = v
		}
	}
	return result
}

// GroupBgpOverLanSchema returns the Azure BGP over LAN attributes shared by the transit and spoke group resources.
func GroupBgpOverLanSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"enable_bgp_over_lan": {
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     false,
			Description: "Enable BGP over LAN on every gateway in the group. Only valid for Azure (8), AzureGov (32) and AzureChina (2048). Requires 'bgp_lan_interfaces_count'. Cannot be disabled once enabled.",
		},
		"bgp_lan_interfaces_count": {
			Type:         schema.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntAtLeast(1),
			Description:  "Number of BGP over LAN interfaces on every gateway in the group. Requires 'enable_bgp_over_lan'. Can only be increased.",
		},
	}
}

// validateGroupBgpOverLan checks 'enable_bgp_over_lan' and 'bgp_lan_interfaces_count' are set together on Azure.
func validateGroupBgpOverLan(cloudType int, enable bool, count int) error {
	if !enable {
		if count > 0 {
			return fmt.Errorf("'bgp_lan_interfaces_count' requires 'enable_bgp_over_lan' to be set to true")
		}
		return nil
	}
	if !goaviatrix.IsCloudType(cloudType, goaviatrix.AzureArmRelatedCloudTypes) {
		return fmt.Errorf("'enable_bgp_over_lan' on a gateway group is only valid for Azure (8), AzureGov (32) or AzureChina (2048)")
	}
	if count == 0 {
		return fmt.Errorf("'bgp_lan_interfaces_count' is required when 'enable_bgp_over_lan' is set to true")
	}
	return nil
}

// validateGroupBgpOverLanChange rejects disabling BGP over LAN or removing interfaces, which the controller does not support.
func validateGroupBgpOverLanChange(d *schema.ResourceData) error {
	if d.HasChange("enable_bgp_over_lan") && !getBool(d, "enable_bgp_over_lan") {
		return fmt.Errorf("disabling BGP over LAN is not supported for gateway group: %s", getString(d, "group_name"))
	}
	oldCount, newCount := d.GetChange("bgp_lan_interfaces_count")
	if mustInt(newCount) < mustInt(oldCount) {
		return fmt.Errorf("decreasing 'bgp_lan_interfaces_count' is not supported for gateway group: %s", getString(d, "group_name"))
	}
	return nil
}

// setGroupBgpOverLan reads the group's BGP over LAN settings into state.
func setGroupBgpOverLan(d *schema.ResourceData, group *goaviatrix.GatewayGroup) {
	mustSet(d, "enable_bgp_over_lan", group.EnableBgpOverLan)
	if group.EnableBgpOverLan {
		mustSet(d, "bgp_lan_interfaces_count", group.BgpLanInterfacesCount)
	} else {
		mustSet(d, "bgp_lan_interfaces_count", nil)
	}
}
