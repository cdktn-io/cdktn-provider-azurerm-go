// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerapp

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ContainerAppConfig struct {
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
	// The ID of the Container App Environment within which this Container App should exist.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#container_app_environment_id ContainerApp#container_app_environment_id}
	ContainerAppEnvironmentId *string `field:"required" json:"containerAppEnvironmentId" yaml:"containerAppEnvironmentId"`
	// The name for this Container App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#name ContainerApp#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#resource_group_name ContainerApp#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The revisions operational mode for the Container App.
	//
	// In `Single` mode, a single revision is in operation at any given time. In `Multiple` mode, more than one revision can be active at a time and can be configured with load distribution via the `traffic_weight` block in the `ingress` configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#revision_mode ContainerApp#revision_mode}
	RevisionMode *string `field:"required" json:"revisionMode" yaml:"revisionMode"`
	// template block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#template ContainerApp#template}
	Template *ContainerAppTemplate `field:"required" json:"template" yaml:"template"`
	// dapr block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#dapr ContainerApp#dapr}
	Dapr *ContainerAppDapr `field:"optional" json:"dapr" yaml:"dapr"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#id ContainerApp#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#identity ContainerApp#identity}
	Identity *ContainerAppIdentity `field:"optional" json:"identity" yaml:"identity"`
	// ingress block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#ingress ContainerApp#ingress}
	Ingress *ContainerAppIngress `field:"optional" json:"ingress" yaml:"ingress"`
	// The maximum of inactive revisions allowed for this Container App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#max_inactive_revisions ContainerApp#max_inactive_revisions}
	MaxInactiveRevisions *float64 `field:"optional" json:"maxInactiveRevisions" yaml:"maxInactiveRevisions"`
	// registry block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#registry ContainerApp#registry}
	Registry interface{} `field:"optional" json:"registry" yaml:"registry"`
	// secret block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#secret ContainerApp#secret}
	Secret interface{} `field:"optional" json:"secret" yaml:"secret"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#tags ContainerApp#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#timeouts ContainerApp#timeouts}
	Timeouts *ContainerAppTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The name of the Workload Profile in the Container App Environment to place this Container App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#workload_profile_name ContainerApp#workload_profile_name}
	WorkloadProfileName *string `field:"optional" json:"workloadProfileName" yaml:"workloadProfileName"`
}

