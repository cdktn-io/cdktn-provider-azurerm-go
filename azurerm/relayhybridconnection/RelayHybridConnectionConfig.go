// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package relayhybridconnection

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type RelayHybridConnectionConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The name of the Azure Relay Hybrid Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/relay_hybrid_connection#name RelayHybridConnection#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the Azure Relay in which to create the Azure Relay Hybrid Connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/relay_hybrid_connection#relay_namespace_name RelayHybridConnection#relay_namespace_name}
	RelayNamespaceName *string `field:"required" json:"relayNamespaceName" yaml:"relayNamespaceName"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/relay_hybrid_connection#resource_group_name RelayHybridConnection#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/relay_hybrid_connection#id RelayHybridConnection#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Whether client authorization is needed for this hybrid connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/relay_hybrid_connection#requires_client_authorization RelayHybridConnection#requires_client_authorization}
	RequiresClientAuthorization interface{} `field:"optional" json:"requiresClientAuthorization" yaml:"requiresClientAuthorization"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/relay_hybrid_connection#timeouts RelayHybridConnection#timeouts}
	Timeouts *RelayHybridConnectionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The usermetadata is a placeholder to store user-defined string data for the hybrid connection endpoint.
	//
	// For example, it can be used to store descriptive data, such as a list of teams and their contact information. Also, user-defined configuration settings can be stored.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/relay_hybrid_connection#user_metadata RelayHybridConnection#user_metadata}
	UserMetadata *string `field:"optional" json:"userMetadata" yaml:"userMetadata"`
}

