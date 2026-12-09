// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package newrelicmonitor


type NewRelicMonitorPlan struct {
	// The date when plan was applied.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/new_relic_monitor#effective_date NewRelicMonitor#effective_date}
	EffectiveDate *string `field:"required" json:"effectiveDate" yaml:"effectiveDate"`
	// The billing cycles.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/new_relic_monitor#billing_cycle NewRelicMonitor#billing_cycle}
	BillingCycle *string `field:"optional" json:"billingCycle" yaml:"billingCycle"`
	// The plan ID published by NewRelic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/new_relic_monitor#plan_id NewRelicMonitor#plan_id}
	PlanId *string `field:"optional" json:"planId" yaml:"planId"`
	// The usage type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/new_relic_monitor#usage_type NewRelicMonitor#usage_type}
	UsageType *string `field:"optional" json:"usageType" yaml:"usageType"`
}

