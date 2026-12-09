// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetesfluxconfiguration


type KubernetesFluxConfigurationKustomizationsPostBuild struct {
	// The key/value pairs holding the variables to be substituted in this Kustomization.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#substitute KubernetesFluxConfiguration#substitute}
	Substitute *map[string]*string `field:"optional" json:"substitute" yaml:"substitute"`
	// substitute_from block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#substitute_from KubernetesFluxConfiguration#substitute_from}
	SubstituteFrom interface{} `field:"optional" json:"substituteFrom" yaml:"substituteFrom"`
}

