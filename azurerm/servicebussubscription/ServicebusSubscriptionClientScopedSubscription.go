// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicebussubscription


type ServicebusSubscriptionClientScopedSubscription struct {
	// The Client ID of the application that created the client-scoped subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_subscription#client_id ServicebusSubscription#client_id}
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// Whether the client scoped subscription is shareable.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_subscription#is_client_scoped_subscription_shareable ServicebusSubscription#is_client_scoped_subscription_shareable}
	IsClientScopedSubscriptionShareable interface{} `field:"optional" json:"isClientScopedSubscriptionShareable" yaml:"isClientScopedSubscriptionShareable"`
}

