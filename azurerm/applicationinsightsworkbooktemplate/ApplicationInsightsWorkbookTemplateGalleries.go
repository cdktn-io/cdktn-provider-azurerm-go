// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationinsightsworkbooktemplate


type ApplicationInsightsWorkbookTemplateGalleries struct {
	// Category for the gallery.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook_template#category ApplicationInsightsWorkbookTemplate#category}
	Category *string `field:"required" json:"category" yaml:"category"`
	// Name of the workbook template in the gallery.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook_template#name ApplicationInsightsWorkbookTemplate#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Order of the template within the gallery.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook_template#order ApplicationInsightsWorkbookTemplate#order}
	Order *float64 `field:"optional" json:"order" yaml:"order"`
	// Azure resource type supported by the gallery.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook_template#resource_type ApplicationInsightsWorkbookTemplate#resource_type}
	ResourceType *string `field:"optional" json:"resourceType" yaml:"resourceType"`
	// Type of workbook supported by the workbook template.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_workbook_template#type ApplicationInsightsWorkbookTemplate#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
}

