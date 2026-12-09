// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storageblob

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StorageBlobConfig struct {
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
	// The name of the storage blob.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#name StorageBlob#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the Storage Container in which this blob should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#storage_container_id StorageBlob#storage_container_id}
	StorageContainerId *string `field:"required" json:"storageContainerId" yaml:"storageContainerId"`
	// The type of the storage blob to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#type StorageBlob#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The access tier of the storage blob.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#access_tier StorageBlob#access_tier}
	AccessTier *string `field:"optional" json:"accessTier" yaml:"accessTier"`
	// Controls the [cache control header](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Cache-Control) content of the response when blob is requested.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#cache_control StorageBlob#cache_control}
	CacheControl *string `field:"optional" json:"cacheControl" yaml:"cacheControl"`
	// The MD5 sum of the blob contents.
	//
	// Cannot be defined if `source_uri` is defined, or if blob type is Append or Page.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#content_md5 StorageBlob#content_md5}
	ContentMd5 *string `field:"optional" json:"contentMd5" yaml:"contentMd5"`
	// The content type of the storage blob. Cannot be defined if `source_uri` is defined.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#content_type StorageBlob#content_type}
	ContentType *string `field:"optional" json:"contentType" yaml:"contentType"`
	// The encryption scope to use for this blob.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#encryption_scope StorageBlob#encryption_scope}
	EncryptionScope *string `field:"optional" json:"encryptionScope" yaml:"encryptionScope"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#id StorageBlob#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// A mapping of metadata to assign to this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#metadata StorageBlob#metadata}
	Metadata *map[string]*string `field:"optional" json:"metadata" yaml:"metadata"`
	// The number of workers per CPU core to run for concurrent uploads.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#parallelism StorageBlob#parallelism}
	Parallelism *float64 `field:"optional" json:"parallelism" yaml:"parallelism"`
	// Used only for `page` blobs to specify the size in bytes of the blob to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#size StorageBlob#size}
	Size *float64 `field:"optional" json:"size" yaml:"size"`
	// An absolute path to a file on the local system.
	//
	// This field cannot be specified for Append blobs and cannot be specified if `source_content` or `source_uri` is specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#source StorageBlob#source}
	Source *string `field:"optional" json:"source" yaml:"source"`
	// The content for this blob which should be defined inline.
	//
	// This field can only be specified for Block blobs and cannot be specified if `source` or `source_uri` is specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#source_content StorageBlob#source_content}
	SourceContent *string `field:"optional" json:"sourceContent" yaml:"sourceContent"`
	// The URI of an existing blob, or a file in the Azure File service, to use as the source contents for the blob to be created.
	//
	// This field cannot be specified for Append blobs and cannot be specified if `source` or `source_content` is specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#source_uri StorageBlob#source_uri}
	SourceUri *string `field:"optional" json:"sourceUri" yaml:"sourceUri"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_blob#timeouts StorageBlob#timeouts}
	Timeouts *StorageBlobTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

