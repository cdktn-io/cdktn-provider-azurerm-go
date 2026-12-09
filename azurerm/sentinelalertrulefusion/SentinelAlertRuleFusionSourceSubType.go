// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelalertrulefusion


type SentinelAlertRuleFusionSourceSubType struct {
	// The Name of the source subtype under a given source signal in Fusion detection.
	//
	// Refer to Fusion alert rule template for supported values.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_alert_rule_fusion#name SentinelAlertRuleFusion#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// A list of severities that are enabled for this source subtype consumed in Fusion detection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_alert_rule_fusion#severities_allowed SentinelAlertRuleFusion#severities_allowed}
	SeveritiesAllowed *[]*string `field:"required" json:"severitiesAllowed" yaml:"severitiesAllowed"`
	// Whether this source subtype under source signal is enabled or disabled in Fusion detection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_alert_rule_fusion#enabled SentinelAlertRuleFusion#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

