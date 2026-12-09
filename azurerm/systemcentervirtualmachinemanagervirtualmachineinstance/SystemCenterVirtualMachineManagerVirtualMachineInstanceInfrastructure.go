// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package systemcentervirtualmachinemanagervirtualmachineinstance


type SystemCenterVirtualMachineManagerVirtualMachineInstanceInfrastructure struct {
	// The type of checkpoint supported for the Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/system_center_virtual_machine_manager_virtual_machine_instance#checkpoint_type SystemCenterVirtualMachineManagerVirtualMachineInstance#checkpoint_type}
	CheckpointType *string `field:"optional" json:"checkpointType" yaml:"checkpointType"`
	// The ID of the System Center Virtual Machine Manager Cloud resource to use for deploying the Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/system_center_virtual_machine_manager_virtual_machine_instance#system_center_virtual_machine_manager_cloud_id SystemCenterVirtualMachineManagerVirtualMachineInstance#system_center_virtual_machine_manager_cloud_id}
	SystemCenterVirtualMachineManagerCloudId *string `field:"optional" json:"systemCenterVirtualMachineManagerCloudId" yaml:"systemCenterVirtualMachineManagerCloudId"`
	// The ID of the System Center Virtual Machine Manager Inventory Item for System Center Virtual Machine Manager Virtual Machine Instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/system_center_virtual_machine_manager_virtual_machine_instance#system_center_virtual_machine_manager_inventory_item_id SystemCenterVirtualMachineManagerVirtualMachineInstance#system_center_virtual_machine_manager_inventory_item_id}
	SystemCenterVirtualMachineManagerInventoryItemId *string `field:"optional" json:"systemCenterVirtualMachineManagerInventoryItemId" yaml:"systemCenterVirtualMachineManagerInventoryItemId"`
	// The ID of the System Center Virtual Machine Manager Virtual Machine Template to use for deploying the Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/system_center_virtual_machine_manager_virtual_machine_instance#system_center_virtual_machine_manager_template_id SystemCenterVirtualMachineManagerVirtualMachineInstance#system_center_virtual_machine_manager_template_id}
	SystemCenterVirtualMachineManagerTemplateId *string `field:"optional" json:"systemCenterVirtualMachineManagerTemplateId" yaml:"systemCenterVirtualMachineManagerTemplateId"`
	// The ID of the System Center Virtual Machine Manager Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/system_center_virtual_machine_manager_virtual_machine_instance#system_center_virtual_machine_manager_virtual_machine_server_id SystemCenterVirtualMachineManagerVirtualMachineInstance#system_center_virtual_machine_manager_virtual_machine_server_id}
	SystemCenterVirtualMachineManagerVirtualMachineServerId *string `field:"optional" json:"systemCenterVirtualMachineManagerVirtualMachineServerId" yaml:"systemCenterVirtualMachineManagerVirtualMachineServerId"`
}

