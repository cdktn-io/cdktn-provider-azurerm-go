// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mysqlflexibleserver


type MysqlFlexibleServerMaintenanceWindow struct {
	// The day of week for maintenance window.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mysql_flexible_server#day_of_week MysqlFlexibleServer#day_of_week}
	DayOfWeek *float64 `field:"optional" json:"dayOfWeek" yaml:"dayOfWeek"`
	// The start hour for maintenance window.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mysql_flexible_server#start_hour MysqlFlexibleServer#start_hour}
	StartHour *float64 `field:"optional" json:"startHour" yaml:"startHour"`
	// The start minute for maintenance window.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mysql_flexible_server#start_minute MysqlFlexibleServer#start_minute}
	StartMinute *float64 `field:"optional" json:"startMinute" yaml:"startMinute"`
}

