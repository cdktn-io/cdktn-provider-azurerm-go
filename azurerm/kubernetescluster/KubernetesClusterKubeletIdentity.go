// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterKubeletIdentity struct {
	// The Client ID of the user-defined Managed Identity to be assigned to the Kubelets.
	//
	// If not specified a Managed Identity is created automatically.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#client_id KubernetesCluster#client_id}
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// The Object ID of the user-defined Managed Identity assigned to the Kubelets.
	//
	// If not specified a Managed Identity is created automatically.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#object_id KubernetesCluster#object_id}
	ObjectId *string `field:"optional" json:"objectId" yaml:"objectId"`
	// The ID of the User Assigned Identity assigned to the Kubelets.
	//
	// If not specified a Managed Identity is created automatically.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#user_assigned_identity_id KubernetesCluster#user_assigned_identity_id}
	UserAssignedIdentityId *string `field:"optional" json:"userAssignedIdentityId" yaml:"userAssignedIdentityId"`
}

