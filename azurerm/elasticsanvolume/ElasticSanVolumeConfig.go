// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package elasticsanvolume

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ElasticSanVolumeConfig struct {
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
	// The name of this Elastic SAN Volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/elastic_san_volume#name ElasticSanVolume#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The size of the Elastic SAN Volume in GiB.
	//
	// The size should be within the remaining capacity of the parent Elastic SAN.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/elastic_san_volume#size_in_gib ElasticSanVolume#size_in_gib}
	SizeInGib *float64 `field:"required" json:"sizeInGib" yaml:"sizeInGib"`
	// The ID of the Volume Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/elastic_san_volume#volume_group_id ElasticSanVolume#volume_group_id}
	VolumeGroupId *string `field:"required" json:"volumeGroupId" yaml:"volumeGroupId"`
	// create_source block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/elastic_san_volume#create_source ElasticSanVolume#create_source}
	CreateSource *ElasticSanVolumeCreateSource `field:"optional" json:"createSource" yaml:"createSource"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/elastic_san_volume#id ElasticSanVolume#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/elastic_san_volume#timeouts ElasticSanVolume#timeouts}
	Timeouts *ElasticSanVolumeTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

