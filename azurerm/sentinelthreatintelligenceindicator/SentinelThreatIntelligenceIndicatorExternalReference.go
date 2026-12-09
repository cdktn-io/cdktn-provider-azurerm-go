// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sentinelthreatintelligenceindicator


type SentinelThreatIntelligenceIndicatorExternalReference struct {
	// The description of the external reference of the Threat Intelligence Indicator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_threat_intelligence_indicator#description SentinelThreatIntelligenceIndicator#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The list of hashes of the external reference of the Threat Intelligence Indicator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_threat_intelligence_indicator#hashes SentinelThreatIntelligenceIndicator#hashes}
	Hashes *map[string]*string `field:"optional" json:"hashes" yaml:"hashes"`
	// The source name of the external reference of the Threat Intelligence Indicator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_threat_intelligence_indicator#source_name SentinelThreatIntelligenceIndicator#source_name}
	SourceName *string `field:"optional" json:"sourceName" yaml:"sourceName"`
	// The URL of the external reference of the Threat Intelligence Indicator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/sentinel_threat_intelligence_indicator#url SentinelThreatIntelligenceIndicator#url}
	Url *string `field:"optional" json:"url" yaml:"url"`
}

