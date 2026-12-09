// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containergroup


type ContainerGroupInitContainerVolume struct {
	// The path on which this volume is to be mounted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#mount_path ContainerGroup#mount_path}
	MountPath *string `field:"required" json:"mountPath" yaml:"mountPath"`
	// The name of the volume mount.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#name ContainerGroup#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Boolean as to whether the mounted volume should be an empty directory.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#empty_dir ContainerGroup#empty_dir}
	EmptyDir interface{} `field:"optional" json:"emptyDir" yaml:"emptyDir"`
	// git_repo block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#git_repo ContainerGroup#git_repo}
	GitRepo *ContainerGroupInitContainerVolumeGitRepo `field:"optional" json:"gitRepo" yaml:"gitRepo"`
	// Whether the volume is to be mounted as read only.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#read_only ContainerGroup#read_only}
	ReadOnly interface{} `field:"optional" json:"readOnly" yaml:"readOnly"`
	// A map of secrets that will be mounted as files in the volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#secret ContainerGroup#secret}
	Secret *map[string]*string `field:"optional" json:"secret" yaml:"secret"`
	// The Azure Storage Share that is to be mounted as a volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#share_name ContainerGroup#share_name}
	ShareName *string `field:"optional" json:"shareName" yaml:"shareName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#storage_account_key ContainerGroup#storage_account_key}.
	StorageAccountKey *string `field:"optional" json:"storageAccountKey" yaml:"storageAccountKey"`
	// The Azure Storage Account from which the volume is to be mounted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#storage_account_name ContainerGroup#storage_account_name}
	StorageAccountName *string `field:"optional" json:"storageAccountName" yaml:"storageAccountName"`
}

