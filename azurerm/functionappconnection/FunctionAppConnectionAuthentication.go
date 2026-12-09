// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package functionappconnection


type FunctionAppConnectionAuthentication struct {
	// The authentication type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/function_app_connection#type FunctionAppConnection#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Service Principal certificate for `servicePrincipal` auth.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/function_app_connection#certificate FunctionAppConnection#certificate}
	Certificate *string `field:"optional" json:"certificate" yaml:"certificate"`
	// Client ID for `userAssignedIdentity` or `servicePrincipal` auth.
	//
	// When `type` is set to `userAssignedIdentity`, `client_id` and `subscription_id` should be either both specified or both not specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/function_app_connection#client_id FunctionAppConnection#client_id}
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// Username or account name for secret auth.
	//
	// `name` and `secret` should be either both specified or both not specified when `type` is set to `secret`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/function_app_connection#name FunctionAppConnection#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Principal ID for `servicePrincipal` auth.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/function_app_connection#principal_id FunctionAppConnection#principal_id}
	PrincipalId *string `field:"optional" json:"principalId" yaml:"principalId"`
	// Password or account key for secret auth.
	//
	// `secret` and `name` should be either both specified or both not specified when `type` is set to `secret`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/function_app_connection#secret FunctionAppConnection#secret}
	Secret *string `field:"optional" json:"secret" yaml:"secret"`
	// Subscription ID for `userAssignedIdentity`. `subscription_id` and `client_id` should be either both specified or both not specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/function_app_connection#subscription_id FunctionAppConnection#subscription_id}
	SubscriptionId *string `field:"optional" json:"subscriptionId" yaml:"subscriptionId"`
}

