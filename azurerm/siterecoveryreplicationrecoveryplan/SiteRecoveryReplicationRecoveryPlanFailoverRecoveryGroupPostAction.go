// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package siterecoveryreplicationrecoveryplan


type SiteRecoveryReplicationRecoveryPlanFailoverRecoveryGroupPostAction struct {
	// Directions of fail over.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#fail_over_directions SiteRecoveryReplicationRecoveryPlan#fail_over_directions}
	FailOverDirections *[]*string `field:"required" json:"failOverDirections" yaml:"failOverDirections"`
	// Types of fail over.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#fail_over_types SiteRecoveryReplicationRecoveryPlan#fail_over_types}
	FailOverTypes *[]*string `field:"required" json:"failOverTypes" yaml:"failOverTypes"`
	// Name of the Action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#name SiteRecoveryReplicationRecoveryPlan#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Type of the action detail.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#type SiteRecoveryReplicationRecoveryPlan#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// The fabric location of runbook or script. It must not be specified when `type` is `ManualActionDetails`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#fabric_location SiteRecoveryReplicationRecoveryPlan#fabric_location}
	FabricLocation *string `field:"optional" json:"fabricLocation" yaml:"fabricLocation"`
	// Instructions of manual action.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#manual_action_instruction SiteRecoveryReplicationRecoveryPlan#manual_action_instruction}
	ManualActionInstruction *string `field:"optional" json:"manualActionInstruction" yaml:"manualActionInstruction"`
	// ID of runbook.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#runbook_id SiteRecoveryReplicationRecoveryPlan#runbook_id}
	RunbookId *string `field:"optional" json:"runbookId" yaml:"runbookId"`
	// Path of action script.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#script_path SiteRecoveryReplicationRecoveryPlan#script_path}
	ScriptPath *string `field:"optional" json:"scriptPath" yaml:"scriptPath"`
}

