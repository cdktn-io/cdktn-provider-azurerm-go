// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package snapshot

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SnapshotConfig struct {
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
	// How the snapshot is to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#create_option Snapshot#create_option}
	CreateOption *string `field:"required" json:"createOption" yaml:"createOption"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#location Snapshot#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Snapshot resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#name Snapshot#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#resource_group_name Snapshot#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The ID of the Disk Access which should be used for this Snapshot.
	//
	// This is used in conjunction with setting `network_access_policy` to `AllowPrivate`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#disk_access_id Snapshot#disk_access_id}
	DiskAccessId *string `field:"optional" json:"diskAccessId" yaml:"diskAccessId"`
	// The size of the Snapshotted Disk in GB.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#disk_size_gb Snapshot#disk_size_gb}
	DiskSizeGb *float64 `field:"optional" json:"diskSizeGb" yaml:"diskSizeGb"`
	// encryption_settings block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#encryption_settings Snapshot#encryption_settings}
	EncryptionSettings *SnapshotEncryptionSettings `field:"optional" json:"encryptionSettings" yaml:"encryptionSettings"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#id Snapshot#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Whether the Snapshot is incremental.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#incremental_enabled Snapshot#incremental_enabled}
	IncrementalEnabled interface{} `field:"optional" json:"incrementalEnabled" yaml:"incrementalEnabled"`
	// Policy for accessing the disk via network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#network_access_policy Snapshot#network_access_policy}
	NetworkAccessPolicy *string `field:"optional" json:"networkAccessPolicy" yaml:"networkAccessPolicy"`
	// Policy for controlling export on the disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#public_network_access_enabled Snapshot#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// A reference to an existing snapshot, when `create_option` is `Copy` or `CopyStart`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#source_resource_id Snapshot#source_resource_id}
	SourceResourceId *string `field:"optional" json:"sourceResourceId" yaml:"sourceResourceId"`
	// The URI to a Managed or Unmanaged Disk.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#source_uri Snapshot#source_uri}
	SourceUri *string `field:"optional" json:"sourceUri" yaml:"sourceUri"`
	// The ID of a Storage Account.
	//
	// Used with `source_uri` to allow authorization during import of unmanaged blobs from a different subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#storage_account_id Snapshot#storage_account_id}
	StorageAccountId *string `field:"optional" json:"storageAccountId" yaml:"storageAccountId"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#tags Snapshot#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/snapshot#timeouts Snapshot#timeouts}
	Timeouts *SnapshotTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

