// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitiveaccount


type CognitiveAccountNetworkInjection struct {
	// What features network injection applies to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_account#scenario CognitiveAccount#scenario}
	Scenario *string `field:"required" json:"scenario" yaml:"scenario"`
	// The ID of the subnet which the Agent Client is injected into.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_account#subnet_id CognitiveAccount#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
}

