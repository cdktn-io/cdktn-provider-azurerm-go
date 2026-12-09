// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networksecurityrule

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type NetworkSecurityRuleConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Whether network traffic is allowed or denied.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#access NetworkSecurityRule#access}
	Access *string `field:"required" json:"access" yaml:"access"`
	// The direction specifies if rule will be evaluated on incoming or outgoing traffic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#direction NetworkSecurityRule#direction}
	Direction *string `field:"required" json:"direction" yaml:"direction"`
	// The name of the security rule. This needs to be unique across all Rules in the Network Security Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#name NetworkSecurityRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the Network Security Group that we want to attach the rule to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#network_security_group_name NetworkSecurityRule#network_security_group_name}
	NetworkSecurityGroupName *string `field:"required" json:"networkSecurityGroupName" yaml:"networkSecurityGroupName"`
	// The priority of the rule.
	//
	// The priority number must be unique for each rule in the collection. The lower the priority number, the higher the priority of the rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#priority NetworkSecurityRule#priority}
	Priority *float64 `field:"required" json:"priority" yaml:"priority"`
	// Network protocol this rule applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#protocol NetworkSecurityRule#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#resource_group_name NetworkSecurityRule#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// A description for this rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#description NetworkSecurityRule#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// CIDR or destination IP range or * to match any IP.
	//
	// Tags such as `VirtualNetwork`, `AzureLoadBalancer` and `Internet` can also be used. Besides, it also supports all available Service Tags like `Sql.WestEurope`, `Storage.EastUS`, etc. You can list the available service tags with the CLI: `az network list-service-tags --location westcentralus`. For further information see [Azure CLI - az network list-service-tags](https://learn.microsoft.com/cli/azure/network?view=azure-cli-latest#az-network-list-service-tags).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#destination_address_prefix NetworkSecurityRule#destination_address_prefix}
	DestinationAddressPrefix *string `field:"optional" json:"destinationAddressPrefix" yaml:"destinationAddressPrefix"`
	// List of destination address prefixes. Tags may not be used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#destination_address_prefixes NetworkSecurityRule#destination_address_prefixes}
	DestinationAddressPrefixes *[]*string `field:"optional" json:"destinationAddressPrefixes" yaml:"destinationAddressPrefixes"`
	// A List of destination Application Security Group IDs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#destination_application_security_group_ids NetworkSecurityRule#destination_application_security_group_ids}
	DestinationApplicationSecurityGroupIds *[]*string `field:"optional" json:"destinationApplicationSecurityGroupIds" yaml:"destinationApplicationSecurityGroupIds"`
	// Destination Port or Range. Integer or range between `0` and `65535` or `*` to match any.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#destination_port_range NetworkSecurityRule#destination_port_range}
	DestinationPortRange *string `field:"optional" json:"destinationPortRange" yaml:"destinationPortRange"`
	// List of destination ports or port ranges.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#destination_port_ranges NetworkSecurityRule#destination_port_ranges}
	DestinationPortRanges *[]*string `field:"optional" json:"destinationPortRanges" yaml:"destinationPortRanges"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#id NetworkSecurityRule#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// CIDR or source IP range or * to match any IP.
	//
	// Tags such as `VirtualNetwork`, `AzureLoadBalancer` and `Internet` can also be used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#source_address_prefix NetworkSecurityRule#source_address_prefix}
	SourceAddressPrefix *string `field:"optional" json:"sourceAddressPrefix" yaml:"sourceAddressPrefix"`
	// List of source address prefixes. Tags may not be used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#source_address_prefixes NetworkSecurityRule#source_address_prefixes}
	SourceAddressPrefixes *[]*string `field:"optional" json:"sourceAddressPrefixes" yaml:"sourceAddressPrefixes"`
	// A List of source Application Security Group IDs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#source_application_security_group_ids NetworkSecurityRule#source_application_security_group_ids}
	SourceApplicationSecurityGroupIds *[]*string `field:"optional" json:"sourceApplicationSecurityGroupIds" yaml:"sourceApplicationSecurityGroupIds"`
	// Source Port or Range. Integer or range between `0` and `65535` or `*` to match any.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#source_port_range NetworkSecurityRule#source_port_range}
	SourcePortRange *string `field:"optional" json:"sourcePortRange" yaml:"sourcePortRange"`
	// List of source ports or port ranges.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#source_port_ranges NetworkSecurityRule#source_port_ranges}
	SourcePortRanges *[]*string `field:"optional" json:"sourcePortRanges" yaml:"sourcePortRanges"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_security_rule#timeouts NetworkSecurityRule#timeouts}
	Timeouts *NetworkSecurityRuleTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

