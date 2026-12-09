// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package videoindexeraccount


type VideoIndexerAccountStorage struct {
	// The ID of the Storage Account to be associated with the Video Indexer Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/video_indexer_account#storage_account_id VideoIndexerAccount#storage_account_id}
	StorageAccountId *string `field:"required" json:"storageAccountId" yaml:"storageAccountId"`
	// The reference to the User Assigned Identity to use to access the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/video_indexer_account#user_assigned_identity_id VideoIndexerAccount#user_assigned_identity_id}
	UserAssignedIdentityId *string `field:"optional" json:"userAssignedIdentityId" yaml:"userAssignedIdentityId"`
}

