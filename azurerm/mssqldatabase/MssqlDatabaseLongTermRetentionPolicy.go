// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqldatabase


type MssqlDatabaseLongTermRetentionPolicy struct {
	// The monthly retention policy for an LTR backup in an ISO 8601 format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#monthly_retention MssqlDatabase#monthly_retention}
	MonthlyRetention *string `field:"optional" json:"monthlyRetention" yaml:"monthlyRetention"`
	// The weekly retention policy for an LTR backup in an ISO 8601 format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#weekly_retention MssqlDatabase#weekly_retention}
	WeeklyRetention *string `field:"optional" json:"weeklyRetention" yaml:"weeklyRetention"`
	// The week of year to take the yearly backup. Value has to be between `1` and `52`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#week_of_year MssqlDatabase#week_of_year}
	WeekOfYear *float64 `field:"optional" json:"weekOfYear" yaml:"weekOfYear"`
	// The yearly retention policy for an LTR backup in an ISO 8601 format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#yearly_retention MssqlDatabase#yearly_retention}
	YearlyRetention *string `field:"optional" json:"yearlyRetention" yaml:"yearlyRetention"`
}

