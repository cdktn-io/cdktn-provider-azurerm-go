// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dynatracemonitor


type DynatraceMonitorPlan struct {
	// Plan ID as published by Dynatrace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_monitor#plan DynatraceMonitor#plan}
	Plan *string `field:"required" json:"plan" yaml:"plan"`
	// Different billing cycles.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_monitor#billing_cycle DynatraceMonitor#billing_cycle}
	BillingCycle *string `field:"optional" json:"billingCycle" yaml:"billingCycle"`
	// Different usage type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dynatrace_monitor#usage_type DynatraceMonitor#usage_type}
	UsageType *string `field:"optional" json:"usageType" yaml:"usageType"`
}

