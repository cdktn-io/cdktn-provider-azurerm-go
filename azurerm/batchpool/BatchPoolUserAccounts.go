// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolUserAccounts struct {
	// The elevation level of the user account.
	//
	// `NonAdmin` - The auto user is a standard user without elevated access. `Admin` - The auto user is a user with elevated access and operates with full Administrator permissions.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#elevation_level BatchPool#elevation_level}
	ElevationLevel *string `field:"required" json:"elevationLevel" yaml:"elevationLevel"`
	// The name of the user account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#name BatchPool#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The password for the user account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#password BatchPool#password}
	Password *string `field:"required" json:"password" yaml:"password"`
	// linux_user_configuration block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#linux_user_configuration BatchPool#linux_user_configuration}
	LinuxUserConfiguration interface{} `field:"optional" json:"linuxUserConfiguration" yaml:"linuxUserConfiguration"`
	// windows_user_configuration block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#windows_user_configuration BatchPool#windows_user_configuration}
	WindowsUserConfiguration interface{} `field:"optional" json:"windowsUserConfiguration" yaml:"windowsUserConfiguration"`
}

