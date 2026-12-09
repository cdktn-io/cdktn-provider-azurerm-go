// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vmwarenetappvolumeattachment

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type VmwareNetappVolumeAttachmentConfig struct {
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
	// The name which should be used for this Azure VMware Solution Private Cloud Netapp File Volume Attachment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_netapp_volume_attachment#name VmwareNetappVolumeAttachment#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The netapp file volume for this Azure VMware Solution Private Cloud Netapp File Volume Attachment to connect to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_netapp_volume_attachment#netapp_volume_id VmwareNetappVolumeAttachment#netapp_volume_id}
	NetappVolumeId *string `field:"required" json:"netappVolumeId" yaml:"netappVolumeId"`
	// The vmware cluster for this Azure VMware Solution Private Cloud Netapp File Volume Attachment to be associated with.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_netapp_volume_attachment#vmware_cluster_id VmwareNetappVolumeAttachment#vmware_cluster_id}
	VmwareClusterId *string `field:"required" json:"vmwareClusterId" yaml:"vmwareClusterId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_netapp_volume_attachment#id VmwareNetappVolumeAttachment#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_netapp_volume_attachment#timeouts VmwareNetappVolumeAttachment#timeouts}
	Timeouts *VmwareNetappVolumeAttachmentTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

