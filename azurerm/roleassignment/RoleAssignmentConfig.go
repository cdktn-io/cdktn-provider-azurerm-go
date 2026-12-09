// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package roleassignment

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type RoleAssignmentConfig struct {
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
	// The ID of the Principal (User, Group or Service Principal) to assign the Role Definition to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#principal_id RoleAssignment#principal_id}
	PrincipalId *string `field:"required" json:"principalId" yaml:"principalId"`
	// The scope at which the Role Assignment applies to, such as `/subscriptions/0b1f6471-1bf0-4dda-aec3-111122223333`, `/subscriptions/0b1f6471-1bf0-4dda-aec3-111122223333/resourceGroups/myGroup`, or `/subscriptions/0b1f6471-1bf0-4dda-aec3-111122223333/resourceGroups/myGroup/providers/Microsoft.Compute/virtualMachines/myVM`, or `/providers/Microsoft.Management/managementGroups/myMG`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#scope RoleAssignment#scope}
	Scope *string `field:"required" json:"scope" yaml:"scope"`
	// The condition that limits the resources that the role can be assigned to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#condition RoleAssignment#condition}
	Condition *string `field:"optional" json:"condition" yaml:"condition"`
	// The version of the condition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#condition_version RoleAssignment#condition_version}
	ConditionVersion *string `field:"optional" json:"conditionVersion" yaml:"conditionVersion"`
	// The delegated Azure Resource ID which contains a Managed Identity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#delegated_managed_identity_resource_id RoleAssignment#delegated_managed_identity_resource_id}
	DelegatedManagedIdentityResourceId *string `field:"optional" json:"delegatedManagedIdentityResourceId" yaml:"delegatedManagedIdentityResourceId"`
	// The description for this Role Assignment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#description RoleAssignment#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#id RoleAssignment#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The UUID for this Role Assignment. If omitted, a UUID will be generated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#name RoleAssignment#name}
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The type of the `principal_id`.
	//
	// It is necessary to explicitly set this attribute when creating Role Assignments if the principal creating the assignment is constrained by ABAC rules that filters on the PrincipalType attribute.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#principal_type RoleAssignment#principal_type}
	PrincipalType *string `field:"optional" json:"principalType" yaml:"principalType"`
	// The Scoped-ID of the Role Definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#role_definition_id RoleAssignment#role_definition_id}
	RoleDefinitionId *string `field:"optional" json:"roleDefinitionId" yaml:"roleDefinitionId"`
	// The name of a built-in Role.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#role_definition_name RoleAssignment#role_definition_name}
	RoleDefinitionName *string `field:"optional" json:"roleDefinitionName" yaml:"roleDefinitionName"`
	// If the `principal_id` is a newly provisioned `Service Principal` set this value to `true` to skip the `Azure Active Directory` check which may fail due to replication lag.
	//
	// This argument is only valid if the `principal_id` is a `Service Principal` identity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#skip_service_principal_aad_check RoleAssignment#skip_service_principal_aad_check}
	SkipServicePrincipalAadCheck interface{} `field:"optional" json:"skipServicePrincipalAadCheck" yaml:"skipServicePrincipalAadCheck"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/role_assignment#timeouts RoleAssignment#timeouts}
	Timeouts *RoleAssignmentTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

