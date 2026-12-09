// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitorautoscalesetting

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MonitorAutoscaleSettingConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#location MonitorAutoscaleSetting#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the AutoScale Setting.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#name MonitorAutoscaleSetting#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// profile block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#profile MonitorAutoscaleSetting#profile}
	Profile interface{} `field:"required" json:"profile" yaml:"profile"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#resource_group_name MonitorAutoscaleSetting#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The resource ID of the resource that the autoscale setting should be added to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#target_resource_id MonitorAutoscaleSetting#target_resource_id}
	TargetResourceId *string `field:"required" json:"targetResourceId" yaml:"targetResourceId"`
	// Whether automatic scaling is enabled for the target resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#enabled MonitorAutoscaleSetting#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#id MonitorAutoscaleSetting#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// notification block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#notification MonitorAutoscaleSetting#notification}
	Notification *MonitorAutoscaleSettingNotification `field:"optional" json:"notification" yaml:"notification"`
	// predictive block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#predictive MonitorAutoscaleSetting#predictive}
	Predictive *MonitorAutoscaleSettingPredictive `field:"optional" json:"predictive" yaml:"predictive"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#tags MonitorAutoscaleSetting#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_autoscale_setting#timeouts MonitorAutoscaleSetting#timeouts}
	Timeouts *MonitorAutoscaleSettingTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

