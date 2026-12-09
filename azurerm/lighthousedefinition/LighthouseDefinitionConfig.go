// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lighthousedefinition

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type LighthouseDefinitionConfig struct {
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
	// authorization block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#authorization LighthouseDefinition#authorization}
	Authorization interface{} `field:"required" json:"authorization" yaml:"authorization"`
	// The ID of the managing tenant.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#managing_tenant_id LighthouseDefinition#managing_tenant_id}
	ManagingTenantId *string `field:"required" json:"managingTenantId" yaml:"managingTenantId"`
	// The name of the Lighthouse Definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#name LighthouseDefinition#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the managed subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#scope LighthouseDefinition#scope}
	Scope *string `field:"required" json:"scope" yaml:"scope"`
	// A description of the Lighthouse Definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#description LighthouseDefinition#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// eligible_authorization block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#eligible_authorization LighthouseDefinition#eligible_authorization}
	EligibleAuthorization interface{} `field:"optional" json:"eligibleAuthorization" yaml:"eligibleAuthorization"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#id LighthouseDefinition#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// A unique UUID/GUID which identifies this lighthouse definition - one will be generated if not specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#lighthouse_definition_id LighthouseDefinition#lighthouse_definition_id}
	LighthouseDefinitionId *string `field:"optional" json:"lighthouseDefinitionId" yaml:"lighthouseDefinitionId"`
	// plan block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#plan LighthouseDefinition#plan}
	Plan *LighthouseDefinitionPlan `field:"optional" json:"plan" yaml:"plan"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lighthouse_definition#timeouts LighthouseDefinition#timeouts}
	Timeouts *LighthouseDefinitionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

