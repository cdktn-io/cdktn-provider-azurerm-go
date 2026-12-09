// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package elasticcloudelasticsearch


type ElasticCloudElasticsearchLogsFilteringTag struct {
	// The type of action which should be taken when the Tag matches the `name` and `value`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/elastic_cloud_elasticsearch#action ElasticCloudElasticsearch#action}
	Action *string `field:"required" json:"action" yaml:"action"`
	// The name (key) of the Tag which should be filtered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/elastic_cloud_elasticsearch#name ElasticCloudElasticsearch#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value of the Tag which should be filtered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/elastic_cloud_elasticsearch#value ElasticCloudElasticsearch#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

