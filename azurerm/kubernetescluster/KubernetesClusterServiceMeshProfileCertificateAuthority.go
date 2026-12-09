// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterServiceMeshProfileCertificateAuthority struct {
	// The certificate chain object name in Azure Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#cert_chain_object_name KubernetesCluster#cert_chain_object_name}
	CertChainObjectName *string `field:"required" json:"certChainObjectName" yaml:"certChainObjectName"`
	// The intermediate certificate object name in Azure Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#cert_object_name KubernetesCluster#cert_object_name}
	CertObjectName *string `field:"required" json:"certObjectName" yaml:"certObjectName"`
	// The intermediate certificate private key object name in Azure Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#key_object_name KubernetesCluster#key_object_name}
	KeyObjectName *string `field:"required" json:"keyObjectName" yaml:"keyObjectName"`
	// The ID of the Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#key_vault_id KubernetesCluster#key_vault_id}
	KeyVaultId *string `field:"required" json:"keyVaultId" yaml:"keyVaultId"`
	// The root certificate object name in Azure Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#root_cert_object_name KubernetesCluster#root_cert_object_name}
	RootCertObjectName *string `field:"required" json:"rootCertObjectName" yaml:"rootCertObjectName"`
}

