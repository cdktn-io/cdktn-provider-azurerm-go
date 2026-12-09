// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package siterecoveryreplicationrecoveryplan


type SiteRecoveryReplicationRecoveryPlanAzureToAzureSettings struct {
	// The Edge Zone within the Azure Region where the VM exists.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#primary_edge_zone SiteRecoveryReplicationRecoveryPlan#primary_edge_zone}
	PrimaryEdgeZone *string `field:"optional" json:"primaryEdgeZone" yaml:"primaryEdgeZone"`
	// The Availability Zone in which the VM is located.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#primary_zone SiteRecoveryReplicationRecoveryPlan#primary_zone}
	PrimaryZone *string `field:"optional" json:"primaryZone" yaml:"primaryZone"`
	// The Edge Zone within the Azure Region where the VM is recovered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#recovery_edge_zone SiteRecoveryReplicationRecoveryPlan#recovery_edge_zone}
	RecoveryEdgeZone *string `field:"optional" json:"recoveryEdgeZone" yaml:"recoveryEdgeZone"`
	// The Availability Zone in which the VM is recovered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/site_recovery_replication_recovery_plan#recovery_zone SiteRecoveryReplicationRecoveryPlan#recovery_zone}
	RecoveryZone *string `field:"optional" json:"recoveryZone" yaml:"recoveryZone"`
}

