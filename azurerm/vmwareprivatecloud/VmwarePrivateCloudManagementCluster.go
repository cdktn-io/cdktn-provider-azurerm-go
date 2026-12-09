// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vmwareprivatecloud


type VmwarePrivateCloudManagementCluster struct {
	// The size of the management cluster. This field can not be updated with `internet_connection_enabled` together.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_private_cloud#size VmwarePrivateCloud#size}
	Size *float64 `field:"required" json:"size" yaml:"size"`
}

