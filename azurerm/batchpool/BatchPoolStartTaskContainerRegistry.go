// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolStartTaskContainerRegistry struct {
	// The container registry URL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#registry_server BatchPool#registry_server}
	RegistryServer *string `field:"required" json:"registryServer" yaml:"registryServer"`
	// The password to log into the registry server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#password BatchPool#password}
	Password *string `field:"optional" json:"password" yaml:"password"`
	// The reference to the User Assigned Identity to use to access an Azure Container Registry instead of username and password.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#user_assigned_identity_id BatchPool#user_assigned_identity_id}
	UserAssignedIdentityId *string `field:"optional" json:"userAssignedIdentityId" yaml:"userAssignedIdentityId"`
	// The user name to log into the registry server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#user_name BatchPool#user_name}
	UserName *string `field:"optional" json:"userName" yaml:"userName"`
}

