// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package netappvolumebucket

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type NetappVolumeBucketConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The S3-compatible name of the bucket.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket#name NetappVolumeBucket#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ARM ID of the parent NetApp Volume the bucket attaches to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket#volume_id NetappVolumeBucket#volume_id}
	VolumeId *string `field:"required" json:"volumeId" yaml:"volumeId"`
	// The CIFS username used by the bucket when accessing volume data over SMB.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket#file_system_cifs_username NetappVolumeBucket#file_system_cifs_username}
	FileSystemCifsUsername *string `field:"optional" json:"fileSystemCifsUsername" yaml:"fileSystemCifsUsername"`
	// file_system_nfs_user block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket#file_system_nfs_user NetappVolumeBucket#file_system_nfs_user}
	FileSystemNfsUser *NetappVolumeBucketFileSystemNfsUser `field:"optional" json:"fileSystemNfsUser" yaml:"fileSystemNfsUser"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket#id NetappVolumeBucket#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// key_vault block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket#key_vault NetappVolumeBucket#key_vault}
	KeyVault *NetappVolumeBucketKeyVault `field:"optional" json:"keyVault" yaml:"keyVault"`
	// The volume sub-path mounted inside the bucket.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket#path NetappVolumeBucket#path}
	Path *string `field:"optional" json:"path" yaml:"path"`
	// The bucket permission level.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket#permissions NetappVolumeBucket#permissions}
	Permissions *string `field:"optional" json:"permissions" yaml:"permissions"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket#timeouts NetappVolumeBucket#timeouts}
	Timeouts *NetappVolumeBucketTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

