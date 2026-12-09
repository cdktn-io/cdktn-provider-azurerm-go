// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package netappvolumebucket


type NetappVolumeBucketFileSystemNfsUser struct {
	// The POSIX group ID used by the bucket when accessing volume data over NFS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket#group_id NetappVolumeBucket#group_id}
	GroupId *float64 `field:"required" json:"groupId" yaml:"groupId"`
	// The POSIX user ID used by the bucket when accessing volume data over NFS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket#user_id NetappVolumeBucket#user_id}
	UserId *float64 `field:"required" json:"userId" yaml:"userId"`
}

