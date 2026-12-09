// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package synapseworkspace

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SynapseWorkspaceConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#location SynapseWorkspace#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name which should be used for this Synapse Workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#name SynapseWorkspace#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#resource_group_name SynapseWorkspace#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The ID of storage Data Lake gen2 filesystem resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#storage_data_lake_gen2_filesystem_id SynapseWorkspace#storage_data_lake_gen2_filesystem_id}
	StorageDataLakeGen2FilesystemId *string `field:"required" json:"storageDataLakeGen2FilesystemId" yaml:"storageDataLakeGen2FilesystemId"`
	// Whether to allow only Entra ID authentication to resources within this Synapse Workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#azuread_authentication_only SynapseWorkspace#azuread_authentication_only}
	AzureadAuthenticationOnly interface{} `field:"optional" json:"azureadAuthenticationOnly" yaml:"azureadAuthenticationOnly"`
	// azure_devops_repo block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#azure_devops_repo SynapseWorkspace#azure_devops_repo}
	AzureDevopsRepo *SynapseWorkspaceAzureDevopsRepo `field:"optional" json:"azureDevopsRepo" yaml:"azureDevopsRepo"`
	// Subnet ID used for computes in workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#compute_subnet_id SynapseWorkspace#compute_subnet_id}
	ComputeSubnetId *string `field:"optional" json:"computeSubnetId" yaml:"computeSubnetId"`
	// customer_managed_key block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#customer_managed_key SynapseWorkspace#customer_managed_key}
	CustomerManagedKey *SynapseWorkspaceCustomerManagedKey `field:"optional" json:"customerManagedKey" yaml:"customerManagedKey"`
	// Whether data exfiltration protection is enabled in this workspace.
	//
	// If set to `true`, `managed_virtual_network_enabled` must also be set to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#data_exfiltration_protection_enabled SynapseWorkspace#data_exfiltration_protection_enabled}
	DataExfiltrationProtectionEnabled interface{} `field:"optional" json:"dataExfiltrationProtectionEnabled" yaml:"dataExfiltrationProtectionEnabled"`
	// github_repo block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#github_repo SynapseWorkspace#github_repo}
	GithubRepo *SynapseWorkspaceGithubRepo `field:"optional" json:"githubRepo" yaml:"githubRepo"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#id SynapseWorkspace#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#identity SynapseWorkspace#identity}
	Identity *SynapseWorkspaceIdentity `field:"optional" json:"identity" yaml:"identity"`
	// Allowed AAD Tenant IDs For Linking.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#linking_allowed_for_aad_tenant_ids SynapseWorkspace#linking_allowed_for_aad_tenant_ids}
	LinkingAllowedForAadTenantIds *[]*string `field:"optional" json:"linkingAllowedForAadTenantIds" yaml:"linkingAllowedForAadTenantIds"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#managed_resource_group_name SynapseWorkspace#managed_resource_group_name}
	ManagedResourceGroupName *string `field:"optional" json:"managedResourceGroupName" yaml:"managedResourceGroupName"`
	// Whether Virtual Network is enabled for all computes in this workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#managed_virtual_network_enabled SynapseWorkspace#managed_virtual_network_enabled}
	ManagedVirtualNetworkEnabled interface{} `field:"optional" json:"managedVirtualNetworkEnabled" yaml:"managedVirtualNetworkEnabled"`
	// Whether public network access is allowed for the Cognitive Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#public_network_access_enabled SynapseWorkspace#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// The ID of Purview Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#purview_id SynapseWorkspace#purview_id}
	PurviewId *string `field:"optional" json:"purviewId" yaml:"purviewId"`
	// The login name of the SQL administrator. If this is not provided `customer_managed_key` must be provided.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#sql_administrator_login SynapseWorkspace#sql_administrator_login}
	SqlAdministratorLogin *string `field:"optional" json:"sqlAdministratorLogin" yaml:"sqlAdministratorLogin"`
	// The Password associated with the `sql_administrator_login` for the SQL administrator. If this is not provided `customer_managed_key` must be provided.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#sql_administrator_login_password SynapseWorkspace#sql_administrator_login_password}
	SqlAdministratorLoginPassword *string `field:"optional" json:"sqlAdministratorLoginPassword" yaml:"sqlAdministratorLoginPassword"`
	// Whether pipelines (running as workspace's System Assigned Identity) are allowed to access SQL pools.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#sql_identity_control_enabled SynapseWorkspace#sql_identity_control_enabled}
	SqlIdentityControlEnabled interface{} `field:"optional" json:"sqlIdentityControlEnabled" yaml:"sqlIdentityControlEnabled"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#tags SynapseWorkspace#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_workspace#timeouts SynapseWorkspace#timeouts}
	Timeouts *SynapseWorkspaceTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

