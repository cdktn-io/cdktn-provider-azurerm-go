// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package synapseworkspace


type SynapseWorkspaceAzureDevopsRepo struct {
	// The Azure DevOps account name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#account_name SynapseWorkspace#account_name}
	AccountName *string `field:"required" json:"accountName" yaml:"accountName"`
	// The collaboration branch of the repository to get code from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#branch_name SynapseWorkspace#branch_name}
	BranchName *string `field:"required" json:"branchName" yaml:"branchName"`
	// The name of the Azure DevOps project.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#project_name SynapseWorkspace#project_name}
	ProjectName *string `field:"required" json:"projectName" yaml:"projectName"`
	// The name of the git repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#repository_name SynapseWorkspace#repository_name}
	RepositoryName *string `field:"required" json:"repositoryName" yaml:"repositoryName"`
	// The root folder within the repository. Set to `/` for the top level.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#root_folder SynapseWorkspace#root_folder}
	RootFolder *string `field:"required" json:"rootFolder" yaml:"rootFolder"`
	// The last commit ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#last_commit_id SynapseWorkspace#last_commit_id}
	LastCommitId *string `field:"optional" json:"lastCommitId" yaml:"lastCommitId"`
	// The ID of the tenant for the Azure DevOps account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#tenant_id SynapseWorkspace#tenant_id}
	TenantId *string `field:"optional" json:"tenantId" yaml:"tenantId"`
}

