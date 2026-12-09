// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolUserAccountsWindowsUserConfiguration struct {
	// The login mode for the user.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#login_mode BatchPool#login_mode}
	LoginMode *string `field:"required" json:"loginMode" yaml:"loginMode"`
}

