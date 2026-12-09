// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventhub


type EventhubRetentionDescription struct {
	// The Cleanup Policy for the EventHub.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#cleanup_policy Eventhub#cleanup_policy}
	CleanupPolicy *string `field:"required" json:"cleanupPolicy" yaml:"cleanupPolicy"`
	// The number of hours to retain the events for this Event Hub.
	//
	// The value is only used when `cleanup_policy` is `Delete`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#retention_time_in_hours Eventhub#retention_time_in_hours}
	RetentionTimeInHours *float64 `field:"optional" json:"retentionTimeInHours" yaml:"retentionTimeInHours"`
	// The number of hours to retain the tombstones markers of a compacted Event Hub.
	//
	// The value is only used when `cleanup_policy` is `Compact`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#tombstone_retention_time_in_hours Eventhub#tombstone_retention_time_in_hours}
	TombstoneRetentionTimeInHours *float64 `field:"optional" json:"tombstoneRetentionTimeInHours" yaml:"tombstoneRetentionTimeInHours"`
}

