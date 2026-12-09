// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package privateendpoint


type PrivateEndpointPrivateServiceConnection struct {
	// Whether the Private Endpoint requires manual approval from the remote resource owner.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#is_manual_connection PrivateEndpoint#is_manual_connection}
	IsManualConnection interface{} `field:"required" json:"isManualConnection" yaml:"isManualConnection"`
	// The Name of the Private Service Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#name PrivateEndpoint#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Service Alias of the Private Link Enabled Remote Resource which this Private Endpoint should be connected to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#private_connection_resource_alias PrivateEndpoint#private_connection_resource_alias}
	PrivateConnectionResourceAlias *string `field:"optional" json:"privateConnectionResourceAlias" yaml:"privateConnectionResourceAlias"`
	// The ID of the Private Link Enabled Remote Resource which this Private Endpoint should be connected to.
	//
	// For a Web App or Function App slot, the parent Web App should be used in this field instead of a reference to the slot itself.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#private_connection_resource_id PrivateEndpoint#private_connection_resource_id}
	PrivateConnectionResourceId *string `field:"optional" json:"privateConnectionResourceId" yaml:"privateConnectionResourceId"`
	// A message passed to the owner of the remote resource when the Private Endpoint attempts to establish the connection to the remote resource.
	//
	// The provider allows a maximum request message length of `140` characters, however the request message maximum length is dependent on the service the Private Endpoint is connected to. Only valid if `is_manual_connection` is set to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#request_message PrivateEndpoint#request_message}
	RequestMessage *string `field:"optional" json:"requestMessage" yaml:"requestMessage"`
	// A list of subresource names which the Private Endpoint can connect to. `subresource_names` corresponds to `group_id`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_endpoint#subresource_names PrivateEndpoint#subresource_names}
	SubresourceNames *[]*string `field:"optional" json:"subresourceNames" yaml:"subresourceNames"`
}

