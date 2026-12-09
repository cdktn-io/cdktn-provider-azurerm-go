// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springclouddevtoolportal


type SpringCloudDevToolPortalSso struct {
	// The public identifier for the application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_dev_tool_portal#client_id SpringCloudDevToolPortal#client_id}
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// The secret known only to the application and the authorization server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_dev_tool_portal#client_secret SpringCloudDevToolPortal#client_secret}
	ClientSecret *string `field:"optional" json:"clientSecret" yaml:"clientSecret"`
	// The URI of a JSON file with generic OIDC provider configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_dev_tool_portal#metadata_url SpringCloudDevToolPortal#metadata_url}
	MetadataUrl *string `field:"optional" json:"metadataUrl" yaml:"metadataUrl"`
	// A list of specific actions applications can be allowed to do on a user's behalf.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_dev_tool_portal#scope SpringCloudDevToolPortal#scope}
	Scope *[]*string `field:"optional" json:"scope" yaml:"scope"`
}

