// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolUserAccountsLinuxUserConfiguration struct {
	// The user ID of the user account.
	//
	// The `uid` and `gid` properties must be specified together or not at all. If not specified the underlying operating system picks the uid.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#gid BatchPool#gid}
	Gid *float64 `field:"optional" json:"gid" yaml:"gid"`
	// The SSH private key for the user account.
	//
	// The private key must not be password protected. The private key is used to automatically configure asymmetric-key based authentication for SSH between nodes in a Linux pool when the pool's enableInterNodeCommunication property is true (it is ignored if enableInterNodeCommunication is false). It does this by placing the key pair into the user's .ssh directory. If not specified, password-less SSH is not configured between nodes (no modification of the user's .ssh directory is done).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#ssh_private_key BatchPool#ssh_private_key}
	SshPrivateKey *string `field:"optional" json:"sshPrivateKey" yaml:"sshPrivateKey"`
	// The group ID for the user account.
	//
	// The `uid` and `gid` properties must be specified together or not at all. If not specified the underlying operating system picks the gid.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#uid BatchPool#uid}
	Uid *float64 `field:"optional" json:"uid" yaml:"uid"`
}

