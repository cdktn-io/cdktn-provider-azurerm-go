// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterBootstrapProfile struct {
	// The artifact source. The source where the artifacts are downloaded from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#artifact_source KubernetesCluster#artifact_source}
	ArtifactSource *string `field:"optional" json:"artifactSource" yaml:"artifactSource"`
	// The resource ID of Azure Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#container_registry_id KubernetesCluster#container_registry_id}
	ContainerRegistryId *string `field:"optional" json:"containerRegistryId" yaml:"containerRegistryId"`
}

