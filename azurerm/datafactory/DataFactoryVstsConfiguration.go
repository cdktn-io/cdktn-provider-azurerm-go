// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactory


type DataFactoryVstsConfiguration struct {
	// The VSTS account name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory#account_name DataFactory#account_name}
	AccountName *string `field:"required" json:"accountName" yaml:"accountName"`
	// The branch of the repository to get code from.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory#branch_name DataFactory#branch_name}
	BranchName *string `field:"required" json:"branchName" yaml:"branchName"`
	// The name of the VSTS project.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory#project_name DataFactory#project_name}
	ProjectName *string `field:"required" json:"projectName" yaml:"projectName"`
	// The name of the git repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory#repository_name DataFactory#repository_name}
	RepositoryName *string `field:"required" json:"repositoryName" yaml:"repositoryName"`
	// The root folder within the repository. Set to `/` for the top level.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory#root_folder DataFactory#root_folder}
	RootFolder *string `field:"required" json:"rootFolder" yaml:"rootFolder"`
	// The Tenant ID associated with the VSTS account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory#tenant_id DataFactory#tenant_id}
	TenantId *string `field:"required" json:"tenantId" yaml:"tenantId"`
	// Whether automated publishing is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory#publishing_enabled DataFactory#publishing_enabled}
	PublishingEnabled interface{} `field:"optional" json:"publishingEnabled" yaml:"publishingEnabled"`
}

