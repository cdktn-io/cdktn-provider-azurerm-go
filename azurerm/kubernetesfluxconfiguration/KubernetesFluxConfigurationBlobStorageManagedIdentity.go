// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetesfluxconfiguration


type KubernetesFluxConfigurationBlobStorageManagedIdentity struct {
	// The client ID for authenticating a Managed Identity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#client_id KubernetesFluxConfiguration#client_id}
	ClientId *string `field:"required" json:"clientId" yaml:"clientId"`
}

