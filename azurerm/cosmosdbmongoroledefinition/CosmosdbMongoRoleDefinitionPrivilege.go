// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cosmosdbmongoroledefinition


type CosmosdbMongoRoleDefinitionPrivilege struct {
	// A list of actions that are allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_mongo_role_definition#actions CosmosdbMongoRoleDefinition#actions}
	Actions *[]*string `field:"required" json:"actions" yaml:"actions"`
	// resource block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cosmosdb_mongo_role_definition#resource CosmosdbMongoRoleDefinition#resource}
	Resource *CosmosdbMongoRoleDefinitionPrivilegeResource `field:"required" json:"resource" yaml:"resource"`
}

