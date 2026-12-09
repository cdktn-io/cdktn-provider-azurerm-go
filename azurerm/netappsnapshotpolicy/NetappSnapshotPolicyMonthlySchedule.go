// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package netappsnapshotpolicy


type NetappSnapshotPolicyMonthlySchedule struct {
	// List of the days of the month when the snapshots will be created, valid range is from 1 to 30.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_snapshot_policy#days_of_month NetappSnapshotPolicy#days_of_month}
	DaysOfMonth *[]*float64 `field:"required" json:"daysOfMonth" yaml:"daysOfMonth"`
	// Hour of the day that the snapshots will be created, valid range is from 0 to 23.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_snapshot_policy#hour NetappSnapshotPolicy#hour}
	Hour *float64 `field:"required" json:"hour" yaml:"hour"`
	// Minute of the hour that the snapshots will be created, valid range is from 0 to 59.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_snapshot_policy#minute NetappSnapshotPolicy#minute}
	Minute *float64 `field:"required" json:"minute" yaml:"minute"`
	// How many hourly snapshots to keep, valid range is from 0 to 255.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_snapshot_policy#snapshots_to_keep NetappSnapshotPolicy#snapshots_to_keep}
	SnapshotsToKeep *float64 `field:"required" json:"snapshotsToKeep" yaml:"snapshotsToKeep"`
}

