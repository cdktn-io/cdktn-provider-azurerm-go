// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualdesktopapplication

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type VirtualDesktopApplicationConfig struct {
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
	// Resource ID for a Virtual Desktop Application Group to associate with the Virtual Desktop Application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#application_group_id VirtualDesktopApplication#application_group_id}
	ApplicationGroupId *string `field:"required" json:"applicationGroupId" yaml:"applicationGroupId"`
	// Whether this published application can be launched with command line arguments provided by the client, command line arguments specified at publish time, or no command line arguments at all.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#command_line_argument_policy VirtualDesktopApplication#command_line_argument_policy}
	CommandLineArgumentPolicy *string `field:"required" json:"commandLineArgumentPolicy" yaml:"commandLineArgumentPolicy"`
	// The name of the Virtual Desktop Application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#name VirtualDesktopApplication#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The file path location of the app on the Virtual Desktop OS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#path VirtualDesktopApplication#path}
	Path *string `field:"required" json:"path" yaml:"path"`
	// Command Line Arguments for Virtual Desktop Application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#command_line_arguments VirtualDesktopApplication#command_line_arguments}
	CommandLineArguments *string `field:"optional" json:"commandLineArguments" yaml:"commandLineArguments"`
	// Option to set a description for the Virtual Desktop Application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#description VirtualDesktopApplication#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Option to set a friendly name for the Virtual Desktop Application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#friendly_name VirtualDesktopApplication#friendly_name}
	FriendlyName *string `field:"optional" json:"friendlyName" yaml:"friendlyName"`
	// The index of the icon you wish to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#icon_index VirtualDesktopApplication#icon_index}
	IconIndex *float64 `field:"optional" json:"iconIndex" yaml:"iconIndex"`
	// The path for an icon which will be used for this Virtual Desktop Application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#icon_path VirtualDesktopApplication#icon_path}
	IconPath *string `field:"optional" json:"iconPath" yaml:"iconPath"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#id VirtualDesktopApplication#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Whether to show the RemoteApp program in the RD Web Access server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#show_in_portal VirtualDesktopApplication#show_in_portal}
	ShowInPortal interface{} `field:"optional" json:"showInPortal" yaml:"showInPortal"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_application#timeouts VirtualDesktopApplication#timeouts}
	Timeouts *VirtualDesktopApplicationTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

