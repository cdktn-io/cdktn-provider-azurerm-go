// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package subnet


type SubnetDelegationServiceDelegation struct {
	// The name of service to delegate to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#name Subnet#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of Actions which should be delegated. This list is specific to the service to delegate to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet#actions Subnet#actions}
	Actions *[]*string `field:"optional" json:"actions" yaml:"actions"`
}

