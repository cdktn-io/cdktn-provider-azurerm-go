// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package netappvolumebucketwithserver


type NetappVolumeBucketWithServerFileSystemNfsUser struct {
	// The POSIX group ID used by the bucket when accessing volume data over NFS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket_with_server#group_id NetappVolumeBucketWithServer#group_id}
	GroupId *float64 `field:"required" json:"groupId" yaml:"groupId"`
	// The POSIX user ID used by the bucket when accessing volume data over NFS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket_with_server#user_id NetappVolumeBucketWithServer#user_id}
	UserId *float64 `field:"required" json:"userId" yaml:"userId"`
}

