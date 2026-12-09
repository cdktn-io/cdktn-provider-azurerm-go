// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerappenvironment


type ContainerAppEnvironmentWorkloadProfile struct {
	// The name of the workload profile.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_environment#name ContainerAppEnvironment#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Workload profile type for the workloads to run on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_environment#workload_profile_type ContainerAppEnvironment#workload_profile_type}
	WorkloadProfileType *string `field:"required" json:"workloadProfileType" yaml:"workloadProfileType"`
	// The maximum number of instances of workload profile that can be deployed in the Container App Environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_environment#maximum_count ContainerAppEnvironment#maximum_count}
	MaximumCount *float64 `field:"optional" json:"maximumCount" yaml:"maximumCount"`
	// The minimum number of instances of workload profile that can be deployed in the Container App Environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_environment#minimum_count ContainerAppEnvironment#minimum_count}
	MinimumCount *float64 `field:"optional" json:"minimumCount" yaml:"minimumCount"`
}

