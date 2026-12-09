// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package elasticsanvolume


type ElasticSanVolumeCreateSource struct {
	// The ID of the source to create the Elastic SAN Volume from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/elastic_san_volume#source_id ElasticSanVolume#source_id}
	SourceId *string `field:"required" json:"sourceId" yaml:"sourceId"`
	// The type of the source to create the Elastic SAN Volume from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/elastic_san_volume#source_type ElasticSanVolume#source_type}
	SourceType *string `field:"required" json:"sourceType" yaml:"sourceType"`
}

