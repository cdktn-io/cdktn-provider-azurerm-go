// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudgateway


type SpringCloudGatewaySso struct {
	// The public identifier for the application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#client_id SpringCloudGateway#client_id}
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// The secret known only to the application and the authorization server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#client_secret SpringCloudGateway#client_secret}
	ClientSecret *string `field:"optional" json:"clientSecret" yaml:"clientSecret"`
	// The URI of Issuer Identifier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#issuer_uri SpringCloudGateway#issuer_uri}
	IssuerUri *string `field:"optional" json:"issuerUri" yaml:"issuerUri"`
	// It defines the specific actions applications can be allowed to do on a user's behalf.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#scope SpringCloudGateway#scope}
	Scope *[]*string `field:"optional" json:"scope" yaml:"scope"`
}

