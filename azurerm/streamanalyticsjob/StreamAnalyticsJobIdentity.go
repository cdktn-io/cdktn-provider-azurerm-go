// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package streamanalyticsjob


type StreamAnalyticsJobIdentity struct {
	// The type of Managed Service Identity to configure on this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#type StreamAnalyticsJob#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// A set of User Assigned Managed Identity IDs to assign to this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#identity_ids StreamAnalyticsJob#identity_ids}
	IdentityIds *[]*string `field:"optional" json:"identityIds" yaml:"identityIds"`
}

