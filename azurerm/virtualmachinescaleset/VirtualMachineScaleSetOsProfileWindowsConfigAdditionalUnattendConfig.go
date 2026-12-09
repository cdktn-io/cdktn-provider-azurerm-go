// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualmachinescaleset


type VirtualMachineScaleSetOsProfileWindowsConfigAdditionalUnattendConfig struct {
	// The name of the component to configure with the added content. The only allowable value is `Microsoft-Windows-Shell-Setup`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#component VirtualMachineScaleSet#component}
	Component *string `field:"required" json:"component" yaml:"component"`
	// The base-64 encoded XML formatted content that is added to the unattend.xml file for the specified path and component.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#content VirtualMachineScaleSet#content}
	Content *string `field:"required" json:"content" yaml:"content"`
	// The name of the pass that the content applies to. The only allowable value is `oobeSystem`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#pass VirtualMachineScaleSet#pass}
	Pass *string `field:"required" json:"pass" yaml:"pass"`
	// The name of the setting to which the content applies.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_machine_scale_set#setting_name VirtualMachineScaleSet#setting_name}
	SettingName *string `field:"required" json:"settingName" yaml:"settingName"`
}

