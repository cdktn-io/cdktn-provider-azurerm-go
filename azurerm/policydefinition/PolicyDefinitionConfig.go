// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package policydefinition

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type PolicyDefinitionConfig struct {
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
	// The display name of the policy definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_definition#display_name PolicyDefinition#display_name}
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// The policy Resource Manager mode that allows you to specify which resource types will be evaluated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_definition#mode PolicyDefinition#mode}
	Mode *string `field:"required" json:"mode" yaml:"mode"`
	// The name of the policy definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_definition#name PolicyDefinition#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The policy type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_definition#policy_type PolicyDefinition#policy_type}
	PolicyType *string `field:"required" json:"policyType" yaml:"policyType"`
	// The description of the policy definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_definition#description PolicyDefinition#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_definition#id PolicyDefinition#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The ID of the Management Group where this policy should be defined.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_definition#management_group_id PolicyDefinition#management_group_id}
	ManagementGroupId *string `field:"optional" json:"managementGroupId" yaml:"managementGroupId"`
	// A JSON string representing additional metadata to include.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_definition#metadata PolicyDefinition#metadata}
	Metadata *string `field:"optional" json:"metadata" yaml:"metadata"`
	// Parameters for the policy definition.
	//
	// This field is a JSON string that allows you to parameterize your policy definition. Reducing the number of parameters forces a new resource to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_definition#parameters PolicyDefinition#parameters}
	Parameters *string `field:"optional" json:"parameters" yaml:"parameters"`
	// The policy rule for the policy definition.
	//
	// This is a JSON string representing the rule that contains an if and a then block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_definition#policy_rule PolicyDefinition#policy_rule}
	PolicyRule *string `field:"optional" json:"policyRule" yaml:"policyRule"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/policy_definition#timeouts PolicyDefinition#timeouts}
	Timeouts *PolicyDefinitionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

