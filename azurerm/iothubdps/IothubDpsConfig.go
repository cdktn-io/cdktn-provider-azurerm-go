// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iothubdps

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IothubDpsConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#location IothubDps#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Iot Device Provisioning Service resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#name IothubDps#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#resource_group_name IothubDps#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// sku block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#sku IothubDps#sku}
	Sku *IothubDpsSku `field:"required" json:"sku" yaml:"sku"`
	// The allocation policy of the IoT Device Provisioning Service (`Hashed`, `GeoLatency` or `Static`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#allocation_policy IothubDps#allocation_policy}
	AllocationPolicy *string `field:"optional" json:"allocationPolicy" yaml:"allocationPolicy"`
	// Whether the IoT Device Provisioning Service has data residency enabled, removing the cross geo-pair disaster recovery.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#data_residency_enabled IothubDps#data_residency_enabled}
	DataResidencyEnabled interface{} `field:"optional" json:"dataResidencyEnabled" yaml:"dataResidencyEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#id IothubDps#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// ip_filter_rule block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#ip_filter_rule IothubDps#ip_filter_rule}
	IpFilterRule interface{} `field:"optional" json:"ipFilterRule" yaml:"ipFilterRule"`
	// linked_hub block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#linked_hub IothubDps#linked_hub}
	LinkedHub interface{} `field:"optional" json:"linkedHub" yaml:"linkedHub"`
	// Whether requests from Public Network are allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#public_network_access_enabled IothubDps#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#tags IothubDps#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_dps#timeouts IothubDps#timeouts}
	Timeouts *IothubDpsTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

