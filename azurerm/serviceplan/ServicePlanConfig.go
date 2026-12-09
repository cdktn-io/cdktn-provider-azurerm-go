// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package serviceplan

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ServicePlanConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#location ServicePlan#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name which should be used for this Service Plan.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#name ServicePlan#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The O/S type for the App Services to be hosted in this plan.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#os_type ServicePlan#os_type}
	OsType *string `field:"required" json:"osType" yaml:"osType"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#resource_group_name ServicePlan#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The SKU for the plan.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#sku_name ServicePlan#sku_name}
	SkuName *string `field:"required" json:"skuName" yaml:"skuName"`
	// The ID of the App Service Environment to create this Service Plan in.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#app_service_environment_id ServicePlan#app_service_environment_id}
	AppServiceEnvironmentId *string `field:"optional" json:"appServiceEnvironmentId" yaml:"appServiceEnvironmentId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#id ServicePlan#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The maximum number of workers to use in an Elastic SKU Plan or Premium Plan that have `premium_plan_auto_scale_enabled` set to `true`.
	//
	// Cannot be set unless using an Elastic or Premium SKU.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#maximum_elastic_worker_count ServicePlan#maximum_elastic_worker_count}
	MaximumElasticWorkerCount *float64 `field:"optional" json:"maximumElasticWorkerCount" yaml:"maximumElasticWorkerCount"`
	// Whether Per Site Scaling should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#per_site_scaling_enabled ServicePlan#per_site_scaling_enabled}
	PerSiteScalingEnabled interface{} `field:"optional" json:"perSiteScalingEnabled" yaml:"perSiteScalingEnabled"`
	// Whether automatic scaling should be enabled for the Premium SKU Plan. Cannot be set unless using a Premium SKU.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#premium_plan_auto_scale_enabled ServicePlan#premium_plan_auto_scale_enabled}
	PremiumPlanAutoScaleEnabled interface{} `field:"optional" json:"premiumPlanAutoScaleEnabled" yaml:"premiumPlanAutoScaleEnabled"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#tags ServicePlan#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#timeouts ServicePlan#timeouts}
	Timeouts *ServicePlanTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The number of Workers (instances) to be allocated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#worker_count ServicePlan#worker_count}
	WorkerCount *float64 `field:"optional" json:"workerCount" yaml:"workerCount"`
	// Whether the Service Plan balances across Availability Zones in the region.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_plan#zone_balancing_enabled ServicePlan#zone_balancing_enabled}
	ZoneBalancingEnabled interface{} `field:"optional" json:"zoneBalancingEnabled" yaml:"zoneBalancingEnabled"`
}

