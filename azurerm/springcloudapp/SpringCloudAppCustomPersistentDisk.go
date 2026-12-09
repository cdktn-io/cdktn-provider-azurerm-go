// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudapp


type SpringCloudAppCustomPersistentDisk struct {
	// The mount path of the persistent disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_app#mount_path SpringCloudApp#mount_path}
	MountPath *string `field:"required" json:"mountPath" yaml:"mountPath"`
	// The share name of the Azure File share.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_app#share_name SpringCloudApp#share_name}
	ShareName *string `field:"required" json:"shareName" yaml:"shareName"`
	// The name of the Spring Cloud Storage.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_app#storage_name SpringCloudApp#storage_name}
	StorageName *string `field:"required" json:"storageName" yaml:"storageName"`
	// These are the mount options for a persistent disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_app#mount_options SpringCloudApp#mount_options}
	MountOptions *[]*string `field:"optional" json:"mountOptions" yaml:"mountOptions"`
	// Whether the persistent disk is a readOnly one.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_app#read_only_enabled SpringCloudApp#read_only_enabled}
	ReadOnlyEnabled interface{} `field:"optional" json:"readOnlyEnabled" yaml:"readOnlyEnabled"`
}

