// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storagesyncserverendpoint

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StorageSyncServerEndpointConfig struct {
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
	// The name which should be used for this Storage Sync.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint#name StorageSyncServerEndpoint#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the Registered Server that will be associate with the Storage Sync Server Endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint#registered_server_id StorageSyncServerEndpoint#registered_server_id}
	RegisteredServerId *string `field:"required" json:"registeredServerId" yaml:"registeredServerId"`
	// The path on the Windows Server to be synced to the Azure file share.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint#server_local_path StorageSyncServerEndpoint#server_local_path}
	ServerLocalPath *string `field:"required" json:"serverLocalPath" yaml:"serverLocalPath"`
	// The ID of the Storage Sync Group where the Storage Sync Server Endpoint should exist.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint#storage_sync_group_id StorageSyncServerEndpoint#storage_sync_group_id}
	StorageSyncGroupId *string `field:"required" json:"storageSyncGroupId" yaml:"storageSyncGroupId"`
	// Whether Cloud Tiering is Enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint#cloud_tiering_enabled StorageSyncServerEndpoint#cloud_tiering_enabled}
	CloudTieringEnabled interface{} `field:"optional" json:"cloudTieringEnabled" yaml:"cloudTieringEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint#id StorageSyncServerEndpoint#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// How the server initially downloads the Azure file share data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint#initial_download_policy StorageSyncServerEndpoint#initial_download_policy}
	InitialDownloadPolicy *string `field:"optional" json:"initialDownloadPolicy" yaml:"initialDownloadPolicy"`
	// How to handle the local cache.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint#local_cache_mode StorageSyncServerEndpoint#local_cache_mode}
	LocalCacheMode *string `field:"optional" json:"localCacheMode" yaml:"localCacheMode"`
	// Files older than the specified age will be tiered to the cloud.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint#tier_files_older_than_days StorageSyncServerEndpoint#tier_files_older_than_days}
	TierFilesOlderThanDays *float64 `field:"optional" json:"tierFilesOlderThanDays" yaml:"tierFilesOlderThanDays"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint#timeouts StorageSyncServerEndpoint#timeouts}
	Timeouts *StorageSyncServerEndpointTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The percentage of free space on the volume to preserve.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint#volume_free_space_percent StorageSyncServerEndpoint#volume_free_space_percent}
	VolumeFreeSpacePercent *float64 `field:"optional" json:"volumeFreeSpacePercent" yaml:"volumeFreeSpacePercent"`
}

