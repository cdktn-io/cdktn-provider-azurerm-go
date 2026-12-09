// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package chaosstudiotarget

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ChaosStudioTargetConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_target#location ChaosStudioTarget#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The Target Resource ID within which this Chaos Studio Target should exist.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_target#target_resource_id ChaosStudioTarget#target_resource_id}
	TargetResourceId *string `field:"required" json:"targetResourceId" yaml:"targetResourceId"`
	// The name of the Chaos Studio Target.
	//
	// This has the format of [publisher]-[targetType] e.g. `Microsoft-StorageAccount`. For supported values see this Target Type column in [this table](https://learn.microsoft.com/azure/chaos-studio/chaos-studio-fault-providers).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_target#target_type ChaosStudioTarget#target_type}
	TargetType *string `field:"required" json:"targetType" yaml:"targetType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_target#id ChaosStudioTarget#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/chaos_studio_target#timeouts ChaosStudioTarget#timeouts}
	Timeouts *ChaosStudioTargetTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

