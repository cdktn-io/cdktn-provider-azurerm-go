// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package apimanagementapischema

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ApiManagementApiSchemaConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_api_schema#api_management_name ApiManagementApiSchema#api_management_name}.
	ApiManagementName *string `field:"required" json:"apiManagementName" yaml:"apiManagementName"`
	// The name of the API within the API Management Service where this API Schema should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_api_schema#api_name ApiManagementApiSchema#api_name}
	ApiName *string `field:"required" json:"apiName" yaml:"apiName"`
	// The content type of the API Schema.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_api_schema#content_type ApiManagementApiSchema#content_type}
	ContentType *string `field:"required" json:"contentType" yaml:"contentType"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_api_schema#resource_group_name ApiManagementApiSchema#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// A unique identifier for this API Schema.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_api_schema#schema_id ApiManagementApiSchema#schema_id}
	SchemaId *string `field:"required" json:"schemaId" yaml:"schemaId"`
	// Types definitions. Used for Swagger/OpenAPI v2/v3 schemas only.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_api_schema#components ApiManagementApiSchema#components}
	Components *string `field:"optional" json:"components" yaml:"components"`
	// Types definitions. Used for Swagger/OpenAPI v1 schemas only.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_api_schema#definitions ApiManagementApiSchema#definitions}
	Definitions *string `field:"optional" json:"definitions" yaml:"definitions"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_api_schema#id ApiManagementApiSchema#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_api_schema#timeouts ApiManagementApiSchema#timeouts}
	Timeouts *ApiManagementApiSchemaTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The JSON escaped string defining the document representing the Schema.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_api_schema#value ApiManagementApiSchema#value}
	Value *string `field:"optional" json:"value" yaml:"value"`
}

