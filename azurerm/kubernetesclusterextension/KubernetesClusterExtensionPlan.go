// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetesclusterextension


type KubernetesClusterExtensionPlan struct {
	// The name of the plan from the marketplace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster_extension#name KubernetesClusterExtension#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The product of the plan from the marketplace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster_extension#product KubernetesClusterExtension#product}
	Product *string `field:"required" json:"product" yaml:"product"`
	// The publisher of the plan.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster_extension#publisher KubernetesClusterExtension#publisher}
	Publisher *string `field:"required" json:"publisher" yaml:"publisher"`
	// The promotion code to use with the plan.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster_extension#promotion_code KubernetesClusterExtension#promotion_code}
	PromotionCode *string `field:"optional" json:"promotionCode" yaml:"promotionCode"`
	// The version of the plan from the marketplace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster_extension#version KubernetesClusterExtension#version}
	Version *string `field:"optional" json:"version" yaml:"version"`
}

