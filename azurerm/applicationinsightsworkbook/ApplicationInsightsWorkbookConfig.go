// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationinsightsworkbook

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ApplicationInsightsWorkbookConfig struct {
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
	// Configuration of this particular workbook. Configuration data is a string containing valid JSON.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#data_json ApplicationInsightsWorkbook#data_json}
	DataJson *string `field:"required" json:"dataJson" yaml:"dataJson"`
	// The user-defined name (display name) of the workbook.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#display_name ApplicationInsightsWorkbook#display_name}
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#location ApplicationInsightsWorkbook#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of this Workbook as a UUID/GUID. It should not contain any uppercase letters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#name ApplicationInsightsWorkbook#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#resource_group_name ApplicationInsightsWorkbook#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Workbook category, as defined by the user at creation time.
	//
	// There may be additional category types beyond the following: `workbook`, `sentinel`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#category ApplicationInsightsWorkbook#category}
	Category *string `field:"optional" json:"category" yaml:"category"`
	// The description of the workbook.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#description ApplicationInsightsWorkbook#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#id ApplicationInsightsWorkbook#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#identity ApplicationInsightsWorkbook#identity}
	Identity *ApplicationInsightsWorkbookIdentity `field:"optional" json:"identity" yaml:"identity"`
	// Resource ID for a source resource. It should not contain any uppercase letters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#source_id ApplicationInsightsWorkbook#source_id}
	SourceId *string `field:"optional" json:"sourceId" yaml:"sourceId"`
	// The Resource Manager ID of the Storage Container when bring your own storage is used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#storage_container_id ApplicationInsightsWorkbook#storage_container_id}
	StorageContainerId *string `field:"optional" json:"storageContainerId" yaml:"storageContainerId"`
	// A mapping of tags which should be assigned to the Workbook.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#tags ApplicationInsightsWorkbook#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook#timeouts ApplicationInsightsWorkbook#timeouts}
	Timeouts *ApplicationInsightsWorkbookTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

