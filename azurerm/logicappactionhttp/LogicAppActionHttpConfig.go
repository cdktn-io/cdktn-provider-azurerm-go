// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package logicappactionhttp

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type LogicAppActionHttpConfig struct {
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
	// The ID of the Logic App Workflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#logic_app_id LogicAppActionHttp#logic_app_id}
	LogicAppId *string `field:"required" json:"logicAppId" yaml:"logicAppId"`
	// The HTTP Method which should be used for this HTTP Action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#method LogicAppActionHttp#method}
	Method *string `field:"required" json:"method" yaml:"method"`
	// The name of the HTTP Action to be created within the Logic App Workflow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#name LogicAppActionHttp#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The URI which will be called when this HTTP Action is triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#uri LogicAppActionHttp#uri}
	Uri *string `field:"required" json:"uri" yaml:"uri"`
	// The HTTP Body that should be sent to the `uri` when this HTTP Action is triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#body LogicAppActionHttp#body}
	Body *string `field:"optional" json:"body" yaml:"body"`
	// A Map of Key-Value Pairs that should be sent to the `uri` when this HTTP Action is triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#headers LogicAppActionHttp#headers}
	Headers *map[string]*string `field:"optional" json:"headers" yaml:"headers"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#id LogicAppActionHttp#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// A Map of Key-Value Pairs that should be sent to the `uri` when this HTTP Action is triggered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#queries LogicAppActionHttp#queries}
	Queries *map[string]*string `field:"optional" json:"queries" yaml:"queries"`
	// run_after block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#run_after LogicAppActionHttp#run_after}
	RunAfter interface{} `field:"optional" json:"runAfter" yaml:"runAfter"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/logic_app_action_http#timeouts LogicAppActionHttp#timeouts}
	Timeouts *LogicAppActionHttpTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

