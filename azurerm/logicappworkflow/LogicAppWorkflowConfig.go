// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicappworkflow

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type LogicAppWorkflowConfig struct {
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
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#location LogicAppWorkflow#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Logic App Workflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#name LogicAppWorkflow#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#resource_group_name LogicAppWorkflow#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// access_control block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#access_control LogicAppWorkflow#access_control}
	AccessControl *LogicAppWorkflowAccessControl `field:"optional" json:"accessControl" yaml:"accessControl"`
	// Whether the Logic App Workflow is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#enabled LogicAppWorkflow#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#id LogicAppWorkflow#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#identity LogicAppWorkflow#identity}
	Identity *LogicAppWorkflowIdentity `field:"optional" json:"identity" yaml:"identity"`
	// The ID of the Integration Service Environment to which this Logic App Workflow belongs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#integration_service_environment_id LogicAppWorkflow#integration_service_environment_id}
	IntegrationServiceEnvironmentId *string `field:"optional" json:"integrationServiceEnvironmentId" yaml:"integrationServiceEnvironmentId"`
	// The ID of the integration account linked by this Logic App Workflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#logic_app_integration_account_id LogicAppWorkflow#logic_app_integration_account_id}
	LogicAppIntegrationAccountId *string `field:"optional" json:"logicAppIntegrationAccountId" yaml:"logicAppIntegrationAccountId"`
	// A map of Key-Value pairs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#parameters LogicAppWorkflow#parameters}
	Parameters *map[string]*string `field:"optional" json:"parameters" yaml:"parameters"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#tags LogicAppWorkflow#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#timeouts LogicAppWorkflow#timeouts}
	Timeouts *LogicAppWorkflowTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// A map of Key-Value pairs of the Parameter Definitions to use for this Logic App Workflow.
	//
	// The key is the parameter name, and the value is a JSON encoded string of the parameter definition (see: <https://learn.microsoft.com/azure/logic-apps/logic-apps-workflow-definition-language#parameters>).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#workflow_parameters LogicAppWorkflow#workflow_parameters}
	WorkflowParameters *map[string]*string `field:"optional" json:"workflowParameters" yaml:"workflowParameters"`
	// The Schema to use for this Logic App Workflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#workflow_schema LogicAppWorkflow#workflow_schema}
	WorkflowSchema *string `field:"optional" json:"workflowSchema" yaml:"workflowSchema"`
	// The version of the Schema used for this Logic App Workflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_workflow#workflow_version LogicAppWorkflow#workflow_version}
	WorkflowVersion *string `field:"optional" json:"workflowVersion" yaml:"workflowVersion"`
}

