// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlfailovergroup


type MssqlFailoverGroupReadWriteEndpointFailoverPolicy struct {
	// The failover policy of the read-write endpoint for the failover group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_failover_group#mode MssqlFailoverGroup#mode}
	Mode *string `field:"required" json:"mode" yaml:"mode"`
	// The grace period in minutes, before failover with data loss is attempted for the read-write endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_failover_group#grace_minutes MssqlFailoverGroup#grace_minutes}
	GraceMinutes *float64 `field:"optional" json:"graceMinutes" yaml:"graceMinutes"`
}

