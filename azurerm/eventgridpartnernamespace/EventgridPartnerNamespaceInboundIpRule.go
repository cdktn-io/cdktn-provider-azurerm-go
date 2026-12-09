// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventgridpartnernamespace


type EventgridPartnerNamespaceInboundIpRule struct {
	// The IP mask (CIDR) to match on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_partner_namespace#ip_mask EventgridPartnerNamespace#ip_mask}
	IpMask *string `field:"required" json:"ipMask" yaml:"ipMask"`
	// The action to take when the rule is matched.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_partner_namespace#action EventgridPartnerNamespace#action}
	Action *string `field:"optional" json:"action" yaml:"action"`
}

