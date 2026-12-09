// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package firewallapplicationrulecollection


type FirewallApplicationRuleCollectionRuleProtocol struct {
	// A port for the connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_application_rule_collection#port FirewallApplicationRuleCollection#port}
	Port *float64 `field:"required" json:"port" yaml:"port"`
	// The type of connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_application_rule_collection#type FirewallApplicationRuleCollection#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

