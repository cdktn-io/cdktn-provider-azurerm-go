// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package synapseworkspace


type SynapseWorkspaceCustomerManagedKey struct {
	// The Azure Key Vault Key Versionless ID to be used as the Customer Managed Key (CMK) for double encryption (e.g. `https://example-keyvault.vault.azure.net/type/cmk/`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#key_versionless_id SynapseWorkspace#key_versionless_id}
	KeyVersionlessId *string `field:"required" json:"keyVersionlessId" yaml:"keyVersionlessId"`
	// An identifier for the key. Name needs to match the name of the key used with the `azurerm_synapse_workspace_key` resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#key_name SynapseWorkspace#key_name}
	KeyName *string `field:"optional" json:"keyName" yaml:"keyName"`
	// The User Assigned Identity ID to be used for accessing the Customer Managed Key for encryption.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#user_assigned_identity_id SynapseWorkspace#user_assigned_identity_id}
	UserAssignedIdentityId *string `field:"optional" json:"userAssignedIdentityId" yaml:"userAssignedIdentityId"`
}

