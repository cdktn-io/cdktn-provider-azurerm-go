// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanageradminrule

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type NetworkManagerAdminRuleConfig struct {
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
	// The action allowed for this Network Manager Admin Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#action NetworkManagerAdminRule#action}
	Action *string `field:"required" json:"action" yaml:"action"`
	// The ID of the Network Manager Admin Rule Collection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#admin_rule_collection_id NetworkManagerAdminRule#admin_rule_collection_id}
	AdminRuleCollectionId *string `field:"required" json:"adminRuleCollectionId" yaml:"adminRuleCollectionId"`
	// Whether the traffic matched against the rule in inbound or outbound.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#direction NetworkManagerAdminRule#direction}
	Direction *string `field:"required" json:"direction" yaml:"direction"`
	// The name which should be used for this Network Manager Admin Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#name NetworkManagerAdminRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The priority of the rule.
	//
	// The priority number must be unique for each rule in the collection. The lower the priority number, the higher the priority of the rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#priority NetworkManagerAdminRule#priority}
	Priority *float64 `field:"required" json:"priority" yaml:"priority"`
	// Which network protocol this Network Manager Admin Rule applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#protocol NetworkManagerAdminRule#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// A description of the Network Manager Admin Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#description NetworkManagerAdminRule#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// destination block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#destination NetworkManagerAdminRule#destination}
	Destination interface{} `field:"optional" json:"destination" yaml:"destination"`
	// A list of strings that specify the destination port ranges.
	//
	// Specify one or more single port number or port ranges such as `1024-65535`. Use `*` to specify any port.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#destination_port_ranges NetworkManagerAdminRule#destination_port_ranges}
	DestinationPortRanges *[]*string `field:"optional" json:"destinationPortRanges" yaml:"destinationPortRanges"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#id NetworkManagerAdminRule#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// source block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#source NetworkManagerAdminRule#source}
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// A list of strings that specify the source port ranges.
	//
	// Specify one or more single port number or port ranges such as `1024-65535`. Use `*` to specify any port.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#source_port_ranges NetworkManagerAdminRule#source_port_ranges}
	SourcePortRanges *[]*string `field:"optional" json:"sourcePortRanges" yaml:"sourcePortRanges"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_admin_rule#timeouts NetworkManagerAdminRule#timeouts}
	Timeouts *NetworkManagerAdminRuleTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

