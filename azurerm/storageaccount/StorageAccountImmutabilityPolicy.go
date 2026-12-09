// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageaccount


type StorageAccountImmutabilityPolicy struct {
	// When enabled, new blocks can be written to an append blob while maintaining immutability protection and compliance.
	//
	// Only new blocks can be added and any existing blocks cannot be modified or deleted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#allow_protected_append_writes StorageAccount#allow_protected_append_writes}
	AllowProtectedAppendWrites interface{} `field:"required" json:"allowProtectedAppendWrites" yaml:"allowProtectedAppendWrites"`
	// The immutability period for the blobs in the container since the policy creation, in days.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#period_since_creation_in_days StorageAccount#period_since_creation_in_days}
	PeriodSinceCreationInDays *float64 `field:"required" json:"periodSinceCreationInDays" yaml:"periodSinceCreationInDays"`
	// The mode of the policy.
	//
	// `Disabled` state disables the policy, `Unlocked` state allows increase and decrease of immutability retention time and also allows toggling allowProtectedAppendWrites property, `Locked` state only allows the increase of the immutability retention time. A policy can only be created in a Disabled or Unlocked state and can be toggled between the two states. Only a policy in an Unlocked state can transition to a Locked state which cannot be reverted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_account#state StorageAccount#state}
	State *string `field:"required" json:"state" yaml:"state"`
}

