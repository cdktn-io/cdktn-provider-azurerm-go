// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package devcenterprojectpool

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DevCenterProjectPoolConfig struct {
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
	// The name of the Dev Center Dev Box Definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#dev_box_definition_name DevCenterProjectPool#dev_box_definition_name}
	DevBoxDefinitionName *string `field:"required" json:"devBoxDefinitionName" yaml:"devBoxDefinitionName"`
	// The name of the Dev Center Attached Network in parent Project of the Dev Center Project Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#dev_center_attached_network_name DevCenterProjectPool#dev_center_attached_network_name}
	DevCenterAttachedNetworkName *string `field:"required" json:"devCenterAttachedNetworkName" yaml:"devCenterAttachedNetworkName"`
	// The ID of the Dev Center Project.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#dev_center_project_id DevCenterProjectPool#dev_center_project_id}
	DevCenterProjectId *string `field:"required" json:"devCenterProjectId" yaml:"devCenterProjectId"`
	// Whether owners of Dev Boxes in the Dev Center Project Pool are added as local administrators on the Dev Box.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#local_administrator_enabled DevCenterProjectPool#local_administrator_enabled}
	LocalAdministratorEnabled interface{} `field:"required" json:"localAdministratorEnabled" yaml:"localAdministratorEnabled"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#location DevCenterProjectPool#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of this Dev Center Project Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#name DevCenterProjectPool#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#id DevCenterProjectPool#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// A list of the regions of the managed Virtual Network.
	//
	// When specified, the Dev Center Project Pool will use a Microsoft managed network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#managed_virtual_network_regions DevCenterProjectPool#managed_virtual_network_regions}
	ManagedVirtualNetworkRegions *[]*string `field:"optional" json:"managedVirtualNetworkRegions" yaml:"managedVirtualNetworkRegions"`
	// Whether Dev Boxes in the Pool will have SSO enabled or disabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#single_sign_on_enabled DevCenterProjectPool#single_sign_on_enabled}
	SingleSignOnEnabled interface{} `field:"optional" json:"singleSignOnEnabled" yaml:"singleSignOnEnabled"`
	// The specified time in minutes to wait before stopping a Dev Center Dev Box once disconnect is detected.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#stop_on_disconnect_grace_period_minutes DevCenterProjectPool#stop_on_disconnect_grace_period_minutes}
	StopOnDisconnectGracePeriodMinutes *float64 `field:"optional" json:"stopOnDisconnectGracePeriodMinutes" yaml:"stopOnDisconnectGracePeriodMinutes"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#tags DevCenterProjectPool#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_pool#timeouts DevCenterProjectPool#timeouts}
	Timeouts *DevCenterProjectPoolTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

