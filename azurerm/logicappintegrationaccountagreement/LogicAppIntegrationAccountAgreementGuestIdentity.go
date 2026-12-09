// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicappintegrationaccountagreement


type LogicAppIntegrationAccountAgreementGuestIdentity struct {
	// The authenticating body that provides unique guest identities to organizations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_agreement#qualifier LogicAppIntegrationAccountAgreement#qualifier}
	Qualifier *string `field:"required" json:"qualifier" yaml:"qualifier"`
	// The value that identifies the documents that your Logic Apps receive.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_integration_account_agreement#value LogicAppIntegrationAccountAgreement#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

