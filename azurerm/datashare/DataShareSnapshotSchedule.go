// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datashare


type DataShareSnapshotSchedule struct {
	// The name of the snapshot schedule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_share#name DataShare#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The interval of the synchronization with the source data.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_share#recurrence DataShare#recurrence}
	Recurrence *string `field:"required" json:"recurrence" yaml:"recurrence"`
	// The synchronization with the source data's start time.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_share#start_time DataShare#start_time}
	StartTime *string `field:"required" json:"startTime" yaml:"startTime"`
}

