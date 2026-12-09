// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package pimeligibleroleassignment

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type PimEligibleRoleAssignmentConfig struct {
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
	// Object ID of the principal for this eligible Role Assignment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/pim_eligible_role_assignment#principal_id PimEligibleRoleAssignment#principal_id}
	PrincipalId *string `field:"required" json:"principalId" yaml:"principalId"`
	// The Role Definition ID for this eligible Role Assignment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/pim_eligible_role_assignment#role_definition_id PimEligibleRoleAssignment#role_definition_id}
	RoleDefinitionId *string `field:"required" json:"roleDefinitionId" yaml:"roleDefinitionId"`
	// The scope for this eligible Role Assignment, should be a valid resource ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/pim_eligible_role_assignment#scope PimEligibleRoleAssignment#scope}
	Scope *string `field:"required" json:"scope" yaml:"scope"`
	// The condition that limits the resources that the role can be assigned to.
	//
	// See the [official conditions documentation](https://learn.microsoft.com/azure/role-based-access-control/conditions-overview#what-are-role-assignment-conditions) for details.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/pim_eligible_role_assignment#condition PimEligibleRoleAssignment#condition}
	Condition *string `field:"optional" json:"condition" yaml:"condition"`
	// The version of the condition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/pim_eligible_role_assignment#condition_version PimEligibleRoleAssignment#condition_version}
	ConditionVersion *string `field:"optional" json:"conditionVersion" yaml:"conditionVersion"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/pim_eligible_role_assignment#id PimEligibleRoleAssignment#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The justification of the Role Assignment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/pim_eligible_role_assignment#justification PimEligibleRoleAssignment#justification}
	Justification *string `field:"optional" json:"justification" yaml:"justification"`
	// schedule block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/pim_eligible_role_assignment#schedule PimEligibleRoleAssignment#schedule}
	Schedule *PimEligibleRoleAssignmentSchedule `field:"optional" json:"schedule" yaml:"schedule"`
	// ticket block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/pim_eligible_role_assignment#ticket PimEligibleRoleAssignment#ticket}
	Ticket *PimEligibleRoleAssignmentTicket `field:"optional" json:"ticket" yaml:"ticket"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/pim_eligible_role_assignment#timeouts PimEligibleRoleAssignment#timeouts}
	Timeouts *PimEligibleRoleAssignmentTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

