// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterAzureActiveDirectoryRoleBasedAccessControl struct {
	// A list of Object IDs of Azure Active Directory Groups which should have Admin Role on the Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#admin_group_object_ids KubernetesCluster#admin_group_object_ids}
	AdminGroupObjectIds *[]*string `field:"optional" json:"adminGroupObjectIds" yaml:"adminGroupObjectIds"`
	// Whether Role Based Access Control based on Azure AD is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#azure_rbac_enabled KubernetesCluster#azure_rbac_enabled}
	AzureRbacEnabled interface{} `field:"optional" json:"azureRbacEnabled" yaml:"azureRbacEnabled"`
	// The Tenant ID used for Azure Active Directory Application.
	//
	// If this isn't specified the Tenant ID of the current Subscription is used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#tenant_id KubernetesCluster#tenant_id}
	TenantId *string `field:"optional" json:"tenantId" yaml:"tenantId"`
}

