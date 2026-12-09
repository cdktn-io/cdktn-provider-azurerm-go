// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package devtestpolicy

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DevTestPolicyConfig struct {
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
	// The Evaluation Type used for this Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_policy#evaluator_type DevTestPolicy#evaluator_type}
	EvaluatorType *string `field:"required" json:"evaluatorType" yaml:"evaluatorType"`
	// The name of the Dev Test Lab in which the Policy should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_policy#lab_name DevTestPolicy#lab_name}
	LabName *string `field:"required" json:"labName" yaml:"labName"`
	// The name of the Dev Test Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_policy#name DevTestPolicy#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the Policy Set within the Dev Test Lab where this policy should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_policy#policy_set_name DevTestPolicy#policy_set_name}
	PolicySetName *string `field:"required" json:"policySetName" yaml:"policySetName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_policy#resource_group_name DevTestPolicy#resource_group_name}.
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The Threshold for this Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_policy#threshold DevTestPolicy#threshold}
	Threshold *string `field:"required" json:"threshold" yaml:"threshold"`
	// A description for the Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_policy#description DevTestPolicy#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The Fact Data for this Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_policy#fact_data DevTestPolicy#fact_data}
	FactData *string `field:"optional" json:"factData" yaml:"factData"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_policy#id DevTestPolicy#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_policy#tags DevTestPolicy#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_test_policy#timeouts DevTestPolicy#timeouts}
	Timeouts *DevTestPolicyTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

