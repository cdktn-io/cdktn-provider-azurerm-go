// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualhub

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type VirtualHubConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#location VirtualHub#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Virtual Hub.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#name VirtualHub#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#resource_group_name VirtualHub#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The Address Prefix which should be used for this Virtual Hub.
	//
	// [The address prefix subnet cannot be smaller than a `/24`. Azure recommends using a `/23`](https://learn.microsoft.com/azure/virtual-wan/virtual-wan-faq#what-is-the-recommended-hub-address-space-during-hub-creation).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#address_prefix VirtualHub#address_prefix}
	AddressPrefix *string `field:"optional" json:"addressPrefix" yaml:"addressPrefix"`
	// Boolean flag to specify whether branch to branch traffic is allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#branch_to_branch_traffic_enabled VirtualHub#branch_to_branch_traffic_enabled}
	BranchToBranchTrafficEnabled interface{} `field:"optional" json:"branchToBranchTrafficEnabled" yaml:"branchToBranchTrafficEnabled"`
	// The hub routing preference.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#hub_routing_preference VirtualHub#hub_routing_preference}
	HubRoutingPreference *string `field:"optional" json:"hubRoutingPreference" yaml:"hubRoutingPreference"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#id VirtualHub#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// route block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#route VirtualHub#route}
	Route interface{} `field:"optional" json:"route" yaml:"route"`
	// The SKU of the Virtual Hub.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#sku VirtualHub#sku}
	Sku *string `field:"optional" json:"sku" yaml:"sku"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#tags VirtualHub#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#timeouts VirtualHub#timeouts}
	Timeouts *VirtualHubTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// Minimum instance capacity for the scaling configuration of the Virtual Hub Router.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#virtual_router_auto_scale_min_capacity VirtualHub#virtual_router_auto_scale_min_capacity}
	VirtualRouterAutoScaleMinCapacity *float64 `field:"optional" json:"virtualRouterAutoScaleMinCapacity" yaml:"virtualRouterAutoScaleMinCapacity"`
	// The ID of a Virtual WAN within which the Virtual Hub should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_hub#virtual_wan_id VirtualHub#virtual_wan_id}
	VirtualWanId *string `field:"optional" json:"virtualWanId" yaml:"virtualWanId"`
}

