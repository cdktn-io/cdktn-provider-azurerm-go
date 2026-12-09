// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automationaccount


type AutomationAccountEncryption struct {
	// The ID of the Key Vault Key which should be used to Encrypt the data in this Automation Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_account#key_vault_key_id AutomationAccount#key_vault_key_id}
	KeyVaultKeyId *string `field:"required" json:"keyVaultKeyId" yaml:"keyVaultKeyId"`
	// The User Assigned Managed Identity ID to be used for accessing the Customer Managed Key for encryption.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_account#user_assigned_identity_id AutomationAccount#user_assigned_identity_id}
	UserAssignedIdentityId *string `field:"optional" json:"userAssignedIdentityId" yaml:"userAssignedIdentityId"`
}

