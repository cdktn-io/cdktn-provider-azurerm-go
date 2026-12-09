// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package horizondbfirewallrule

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type HorizondbFirewallRuleConfig struct {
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
	// The last IPv4 address in the allowed range.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_firewall_rule#end_ip_address HorizondbFirewallRule#end_ip_address}
	EndIpAddress *string `field:"required" json:"endIpAddress" yaml:"endIpAddress"`
	// The ID of the HorizonDB Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_firewall_rule#horizondb_pool_id HorizondbFirewallRule#horizondb_pool_id}
	HorizondbPoolId *string `field:"required" json:"horizondbPoolId" yaml:"horizondbPoolId"`
	// The name of the HorizonDB Firewall Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_firewall_rule#name HorizondbFirewallRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The first IPv4 address in the allowed range.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_firewall_rule#start_ip_address HorizondbFirewallRule#start_ip_address}
	StartIpAddress *string `field:"required" json:"startIpAddress" yaml:"startIpAddress"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_firewall_rule#id HorizondbFirewallRule#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_firewall_rule#timeouts HorizondbFirewallRule#timeouts}
	Timeouts *HorizondbFirewallRuleTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

