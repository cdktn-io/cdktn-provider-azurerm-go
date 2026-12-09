// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package synapseworkspace


type SynapseWorkspaceGithubRepo struct {
	// The GitHub account name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#account_name SynapseWorkspace#account_name}
	AccountName *string `field:"required" json:"accountName" yaml:"accountName"`
	// The collaboration branch of the repository to get code from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#branch_name SynapseWorkspace#branch_name}
	BranchName *string `field:"required" json:"branchName" yaml:"branchName"`
	// The name of the git repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#repository_name SynapseWorkspace#repository_name}
	RepositoryName *string `field:"required" json:"repositoryName" yaml:"repositoryName"`
	// The root folder within the repository. Set to `/` for the top level.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#root_folder SynapseWorkspace#root_folder}
	RootFolder *string `field:"required" json:"rootFolder" yaml:"rootFolder"`
	// The GitHub Enterprise host name. For example: `https://github.<mydomain>.com`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#git_url SynapseWorkspace#git_url}
	GitUrl *string `field:"optional" json:"gitUrl" yaml:"gitUrl"`
	// The last commit ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#last_commit_id SynapseWorkspace#last_commit_id}
	LastCommitId *string `field:"optional" json:"lastCommitId" yaml:"lastCommitId"`
}

