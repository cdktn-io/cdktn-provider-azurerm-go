// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package searchservicedatasourceblob

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SearchServiceDatasourceBlobConfig struct {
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
	// The connection string to the Azure Blob Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#connection_string_wo SearchServiceDatasourceBlob#connection_string_wo}
	ConnectionStringWo *string `field:"required" json:"connectionStringWo" yaml:"connectionStringWo"`
	// An integer value used to trigger an update for `connection_string_wo`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#connection_string_wo_version SearchServiceDatasourceBlob#connection_string_wo_version}
	ConnectionStringWoVersion *float64 `field:"required" json:"connectionStringWoVersion" yaml:"connectionStringWoVersion"`
	// The name of the Azure Blob Storage Container from which to read data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#container_name SearchServiceDatasourceBlob#container_name}
	ContainerName *string `field:"required" json:"containerName" yaml:"containerName"`
	// The name of the Search Service Blob Data Source.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#name SearchServiceDatasourceBlob#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The endpoint of the Search Service in which this Blob Data Source should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#search_service_endpoint SearchServiceDatasourceBlob#search_service_endpoint}
	SearchServiceEndpoint *string `field:"required" json:"searchServiceEndpoint" yaml:"searchServiceEndpoint"`
	// A query string that filters the set of blobs in the container.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#container_query SearchServiceDatasourceBlob#container_query}
	ContainerQuery *string `field:"optional" json:"containerQuery" yaml:"containerQuery"`
	// A description for this Search Service Blob Data Source.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#description SearchServiceDatasourceBlob#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// encryption_key block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#encryption_key SearchServiceDatasourceBlob#encryption_key}
	EncryptionKey *SearchServiceDatasourceBlobEncryptionKey `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#id SearchServiceDatasourceBlob#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The name of the column that indicates soft deletion of a blob.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#soft_delete_column_name SearchServiceDatasourceBlob#soft_delete_column_name}
	SoftDeleteColumnName *string `field:"optional" json:"softDeleteColumnName" yaml:"softDeleteColumnName"`
	// The value in the `soft_delete_column_name` column that indicates a soft-deleted blob.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#soft_delete_marker_value SearchServiceDatasourceBlob#soft_delete_marker_value}
	SoftDeleteMarkerValue *string `field:"optional" json:"softDeleteMarkerValue" yaml:"softDeleteMarkerValue"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service_datasource_blob#timeouts SearchServiceDatasourceBlob#timeouts}
	Timeouts *SearchServiceDatasourceBlobTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

