// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicappintegrationaccountpartner


type LogicAppIntegrationAccountPartnerBusinessIdentity struct {
	// The authenticating body that provides unique business identities to organizations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_partner#qualifier LogicAppIntegrationAccountPartner#qualifier}
	Qualifier *string `field:"required" json:"qualifier" yaml:"qualifier"`
	// The value that identifies the documents that your Logic Apps receive.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_partner#value LogicAppIntegrationAccountPartner#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

