// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelalertrulefusion


type SentinelAlertRuleFusionSource struct {
	// The name of the Fusion source signal. Refer to Fusion alert rule template for supported values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_alert_rule_fusion#name SentinelAlertRuleFusion#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Whether this source signal is enabled or disabled in Fusion detection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_alert_rule_fusion#enabled SentinelAlertRuleFusion#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// sub_type block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_alert_rule_fusion#sub_type SentinelAlertRuleFusion#sub_type}
	SubType interface{} `field:"optional" json:"subType" yaml:"subType"`
}

