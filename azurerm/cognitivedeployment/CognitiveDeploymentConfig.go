// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitivedeployment

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type CognitiveDeploymentConfig struct {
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
	// The ID of the Cognitive Services Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#cognitive_account_id CognitiveDeployment#cognitive_account_id}
	CognitiveAccountId *string `field:"required" json:"cognitiveAccountId" yaml:"cognitiveAccountId"`
	// model block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#model CognitiveDeployment#model}
	Model *CognitiveDeploymentModel `field:"required" json:"model" yaml:"model"`
	// The name of the Cognitive Services Account Deployment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#name CognitiveDeployment#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// sku block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#sku CognitiveDeployment#sku}
	Sku *CognitiveDeploymentSku `field:"required" json:"sku" yaml:"sku"`
	// Whether dynamic throttling is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#dynamic_throttling_enabled CognitiveDeployment#dynamic_throttling_enabled}
	DynamicThrottlingEnabled interface{} `field:"optional" json:"dynamicThrottlingEnabled" yaml:"dynamicThrottlingEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#id CognitiveDeployment#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The name of RAI policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#rai_policy_name CognitiveDeployment#rai_policy_name}
	RaiPolicyName *string `field:"optional" json:"raiPolicyName" yaml:"raiPolicyName"`
	// The name of the deployment that should serve requests when this deployment would have otherwise been throttled due to reaching its throughput limit.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#spillover_deployment_name CognitiveDeployment#spillover_deployment_name}
	SpilloverDeploymentName *string `field:"optional" json:"spilloverDeploymentName" yaml:"spilloverDeploymentName"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#timeouts CognitiveDeployment#timeouts}
	Timeouts *CognitiveDeploymentTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// Deployment model version upgrade option.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#version_upgrade_option CognitiveDeployment#version_upgrade_option}
	VersionUpgradeOption *string `field:"optional" json:"versionUpgradeOption" yaml:"versionUpgradeOption"`
}

