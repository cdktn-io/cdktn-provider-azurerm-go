// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package bastionhost

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type BastionHostConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#location BastionHost#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#name BastionHost#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#resource_group_name BastionHost#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Whether Copy/Paste feature is enabled for the Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#copy_paste_enabled BastionHost#copy_paste_enabled}
	CopyPasteEnabled interface{} `field:"optional" json:"copyPasteEnabled" yaml:"copyPasteEnabled"`
	// Whether File Copy feature is enabled for the Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#file_copy_enabled BastionHost#file_copy_enabled}
	FileCopyEnabled interface{} `field:"optional" json:"fileCopyEnabled" yaml:"fileCopyEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#id BastionHost#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// ip_configuration block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#ip_configuration BastionHost#ip_configuration}
	IpConfiguration *BastionHostIpConfiguration `field:"optional" json:"ipConfiguration" yaml:"ipConfiguration"`
	// Whether IP Connect feature is enabled for the Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#ip_connect_enabled BastionHost#ip_connect_enabled}
	IpConnectEnabled interface{} `field:"optional" json:"ipConnectEnabled" yaml:"ipConnectEnabled"`
	// Whether Kerberos authentication feature is enabled for the Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#kerberos_enabled BastionHost#kerberos_enabled}
	KerberosEnabled interface{} `field:"optional" json:"kerberosEnabled" yaml:"kerberosEnabled"`
	// The number of scale units with which to provision the Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#scale_units BastionHost#scale_units}
	ScaleUnits *float64 `field:"optional" json:"scaleUnits" yaml:"scaleUnits"`
	// Whether Session Recording feature is enabled for the Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#session_recording_enabled BastionHost#session_recording_enabled}
	SessionRecordingEnabled interface{} `field:"optional" json:"sessionRecordingEnabled" yaml:"sessionRecordingEnabled"`
	// Whether Shareable Link feature is enabled for the Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#shareable_link_enabled BastionHost#shareable_link_enabled}
	ShareableLinkEnabled interface{} `field:"optional" json:"shareableLinkEnabled" yaml:"shareableLinkEnabled"`
	// The SKU of the Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#sku BastionHost#sku}
	Sku *string `field:"optional" json:"sku" yaml:"sku"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#tags BastionHost#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#timeouts BastionHost#timeouts}
	Timeouts *BastionHostTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// Whether Tunneling feature is enabled for the Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#tunneling_enabled BastionHost#tunneling_enabled}
	TunnelingEnabled interface{} `field:"optional" json:"tunnelingEnabled" yaml:"tunnelingEnabled"`
	// The ID of the Virtual Network for the Developer Bastion Host.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#virtual_network_id BastionHost#virtual_network_id}
	VirtualNetworkId *string `field:"optional" json:"virtualNetworkId" yaml:"virtualNetworkId"`
	// A set of availability zones to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/bastion_host#zones BastionHost#zones}
	Zones *[]*string `field:"optional" json:"zones" yaml:"zones"`
}

