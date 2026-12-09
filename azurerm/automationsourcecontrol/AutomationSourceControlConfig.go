// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automationsourcecontrol

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AutomationSourceControlConfig struct {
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
	// The ID of Automation Account to manage this Source Control.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#automation_account_id AutomationSourceControl#automation_account_id}
	AutomationAccountId *string `field:"required" json:"automationAccountId" yaml:"automationAccountId"`
	// The folder path of the source control. This Path must be relative.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#folder_path AutomationSourceControl#folder_path}
	FolderPath *string `field:"required" json:"folderPath" yaml:"folderPath"`
	// The name which should be used for this Automation Source Control.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#name AutomationSourceControl#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Repository URL of the source control.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#repository_url AutomationSourceControl#repository_url}
	RepositoryUrl *string `field:"required" json:"repositoryUrl" yaml:"repositoryUrl"`
	// security block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#security AutomationSourceControl#security}
	Security *AutomationSourceControlSecurity `field:"required" json:"security" yaml:"security"`
	// The source type of Source Control.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#source_control_type AutomationSourceControl#source_control_type}
	SourceControlType *string `field:"required" json:"sourceControlType" yaml:"sourceControlType"`
	// Whether to automatically sync the Source Control.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#automatic_sync AutomationSourceControl#automatic_sync}
	AutomaticSync interface{} `field:"optional" json:"automaticSync" yaml:"automaticSync"`
	// The repo branch of the Source Control. Empty value is valid only for `VsoTfvc`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#branch AutomationSourceControl#branch}
	Branch *string `field:"optional" json:"branch" yaml:"branch"`
	// A short description of the Source Control.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#description AutomationSourceControl#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#id AutomationSourceControl#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Whether auto publish the Source Control.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#publish_runbook_enabled AutomationSourceControl#publish_runbook_enabled}
	PublishRunbookEnabled interface{} `field:"optional" json:"publishRunbookEnabled" yaml:"publishRunbookEnabled"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_source_control#timeouts AutomationSourceControl#timeouts}
	Timeouts *AutomationSourceControlTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

