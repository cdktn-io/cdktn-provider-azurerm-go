// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dedicatedhost

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DedicatedHostConfig struct {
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
	// The ID of the Dedicated Host Group where the Dedicated Host should exist.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_host#dedicated_host_group_id DedicatedHost#dedicated_host_group_id}
	DedicatedHostGroupId *string `field:"required" json:"dedicatedHostGroupId" yaml:"dedicatedHostGroupId"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_host#location DedicatedHost#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of this Dedicated Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_host#name DedicatedHost#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The fault domain of the Dedicated Host Group in which to create the Dedicated Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_host#platform_fault_domain DedicatedHost#platform_fault_domain}
	PlatformFaultDomain *float64 `field:"required" json:"platformFaultDomain" yaml:"platformFaultDomain"`
	// The SKU name of the Dedicated Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_host#sku_name DedicatedHost#sku_name}
	SkuName *string `field:"required" json:"skuName" yaml:"skuName"`
	// Whether the Dedicated Host should automatically be replaced in case of a Hardware Failure.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_host#auto_replace_on_failure DedicatedHost#auto_replace_on_failure}
	AutoReplaceOnFailure interface{} `field:"optional" json:"autoReplaceOnFailure" yaml:"autoReplaceOnFailure"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_host#id DedicatedHost#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The software license type that will be applied to the VMs deployed on the Dedicated Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_host#license_type DedicatedHost#license_type}
	LicenseType *string `field:"optional" json:"licenseType" yaml:"licenseType"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_host#tags DedicatedHost#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dedicated_host#timeouts DedicatedHost#timeouts}
	Timeouts *DedicatedHostTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

