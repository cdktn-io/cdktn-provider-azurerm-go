// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package netapppool

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type NetappPoolConfig struct {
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
	// The name of the NetApp account in which the NetApp Pool should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#account_name NetappPool#account_name}
	AccountName *string `field:"required" json:"accountName" yaml:"accountName"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#location NetappPool#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the NetApp Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#name NetappPool#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#resource_group_name NetappPool#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The service level of the file system.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#service_level NetappPool#service_level}
	ServiceLevel *string `field:"required" json:"serviceLevel" yaml:"serviceLevel"`
	// Provisioned size of the pool in TB.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#size_in_tb NetappPool#size_in_tb}
	SizeInTb *float64 `field:"required" json:"sizeInTb" yaml:"sizeInTb"`
	// Whether the NetApp Pool can hold cool access enabled volumes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#cool_access_enabled NetappPool#cool_access_enabled}
	CoolAccessEnabled interface{} `field:"optional" json:"coolAccessEnabled" yaml:"coolAccessEnabled"`
	// The custom throughput for the pool in MiB/s.
	//
	// Minimum value is `128`. This field can only be set when `service_level` is set to `Flexible` and `qos_type` is set to `Manual`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#custom_throughput_mibps NetappPool#custom_throughput_mibps}
	CustomThroughputMibps *float64 `field:"optional" json:"customThroughputMibps" yaml:"customThroughputMibps"`
	// The encryption type of the pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#encryption_type NetappPool#encryption_type}
	EncryptionType *string `field:"optional" json:"encryptionType" yaml:"encryptionType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#id NetappPool#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// QoS Type of the pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#qos_type NetappPool#qos_type}
	QosType *string `field:"optional" json:"qosType" yaml:"qosType"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#tags NetappPool#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_pool#timeouts NetappPool#timeouts}
	Timeouts *NetappPoolTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

