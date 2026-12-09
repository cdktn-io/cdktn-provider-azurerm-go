// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package backuppolicyvm


type BackupPolicyVmInstantRestoreResourceGroup struct {
	// The prefix for the `instant_restore_resource_group` name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#prefix BackupPolicyVm#prefix}
	Prefix *string `field:"required" json:"prefix" yaml:"prefix"`
	// The suffix for the `instant_restore_resource_group` name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm#suffix BackupPolicyVm#suffix}
	Suffix *string `field:"optional" json:"suffix" yaml:"suffix"`
}

