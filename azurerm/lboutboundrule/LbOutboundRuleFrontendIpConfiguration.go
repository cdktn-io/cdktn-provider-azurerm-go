// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lboutboundrule


type LbOutboundRuleFrontendIpConfiguration struct {
	// The name of the Frontend IP Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_outbound_rule#name LbOutboundRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

