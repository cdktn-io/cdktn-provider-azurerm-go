// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetesfluxconfiguration


type KubernetesFluxConfigurationKustomizationsPostBuildSubstituteFrom struct {
	// The source kind to hold the variables to be used in substitution.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#kind KubernetesFluxConfiguration#kind}
	Kind *string `field:"required" json:"kind" yaml:"kind"`
	// The name of the ConfigMap/Secret that holds the variables to be used in substitution.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#name KubernetesFluxConfiguration#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Whether to proceed without ConfigMap/Secret if it is not present.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#optional KubernetesFluxConfiguration#optional}
	Optional interface{} `field:"optional" json:"optional" yaml:"optional"`
}

