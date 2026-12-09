// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package firewallnatrulecollection


type FirewallNatRuleCollectionRule struct {
	// A list of destination IP addresses and/or IP ranges.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_nat_rule_collection#destination_addresses FirewallNatRuleCollection#destination_addresses}
	DestinationAddresses *[]*string `field:"required" json:"destinationAddresses" yaml:"destinationAddresses"`
	// A list of destination ports.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_nat_rule_collection#destination_ports FirewallNatRuleCollection#destination_ports}
	DestinationPorts *[]*string `field:"required" json:"destinationPorts" yaml:"destinationPorts"`
	// The name of the rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_nat_rule_collection#name FirewallNatRuleCollection#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of protocols. If `action` is `Dnat`, protocols can only be `TCP` and `UDP`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_nat_rule_collection#protocols FirewallNatRuleCollection#protocols}
	Protocols *[]*string `field:"required" json:"protocols" yaml:"protocols"`
	// The address of the service behind the Firewall.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_nat_rule_collection#translated_address FirewallNatRuleCollection#translated_address}
	TranslatedAddress *string `field:"required" json:"translatedAddress" yaml:"translatedAddress"`
	// The port of the service behind the Firewall.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_nat_rule_collection#translated_port FirewallNatRuleCollection#translated_port}
	TranslatedPort *string `field:"required" json:"translatedPort" yaml:"translatedPort"`
	// A description for the rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_nat_rule_collection#description FirewallNatRuleCollection#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// A list of source IP addresses and/or IP ranges.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_nat_rule_collection#source_addresses FirewallNatRuleCollection#source_addresses}
	SourceAddresses *[]*string `field:"optional" json:"sourceAddresses" yaml:"sourceAddresses"`
	// A list of source IP Group IDs for the rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_nat_rule_collection#source_ip_groups FirewallNatRuleCollection#source_ip_groups}
	SourceIpGroups *[]*string `field:"optional" json:"sourceIpGroups" yaml:"sourceIpGroups"`
}

