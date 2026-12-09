// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package arckubernetesclusterextension


type ArcKubernetesClusterExtensionIdentity struct {
	// The type of Managed Service Identity to configure on this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#type ArcKubernetesClusterExtension#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

