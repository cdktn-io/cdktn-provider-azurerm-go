// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package paloaltolocalrulestackrule


type PaloAltoLocalRulestackRuleDestination struct {
	// A list of CIDR ranges.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/palo_alto_local_rulestack_rule#cidrs PaloAltoLocalRulestackRule#cidrs}
	Cidrs *[]*string `field:"optional" json:"cidrs" yaml:"cidrs"`
	// A list of ISO3361-1 Alpha-2 Country codes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/palo_alto_local_rulestack_rule#countries PaloAltoLocalRulestackRule#countries}
	Countries *[]*string `field:"optional" json:"countries" yaml:"countries"`
	// A list of Feeds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/palo_alto_local_rulestack_rule#feeds PaloAltoLocalRulestackRule#feeds}
	Feeds *[]*string `field:"optional" json:"feeds" yaml:"feeds"`
	// A list of FQDN lists.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/palo_alto_local_rulestack_rule#local_rulestack_fqdn_list_ids PaloAltoLocalRulestackRule#local_rulestack_fqdn_list_ids}
	LocalRulestackFqdnListIds *[]*string `field:"optional" json:"localRulestackFqdnListIds" yaml:"localRulestackFqdnListIds"`
	// A list of Prefix Lists.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/palo_alto_local_rulestack_rule#local_rulestack_prefix_list_ids PaloAltoLocalRulestackRule#local_rulestack_prefix_list_ids}
	LocalRulestackPrefixListIds *[]*string `field:"optional" json:"localRulestackPrefixListIds" yaml:"localRulestackPrefixListIds"`
}

