// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnfrontdoorsecuritypolicy


type CdnFrontdoorSecurityPolicySecurityPoliciesFirewallAssociationDomain struct {
	// The Resource ID of the **Front Door Custom Domain** or **Front Door Endpoint** that should be bound to this Front Door Security Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_frontdoor_security_policy#cdn_frontdoor_domain_id CdnFrontdoorSecurityPolicy#cdn_frontdoor_domain_id}
	CdnFrontdoorDomainId *string `field:"required" json:"cdnFrontdoorDomainId" yaml:"cdnFrontdoorDomainId"`
}

