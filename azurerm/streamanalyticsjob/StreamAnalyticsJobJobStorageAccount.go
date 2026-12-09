// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package streamanalyticsjob


type StreamAnalyticsJobJobStorageAccount struct {
	// The name of the Azure Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#account_name StreamAnalyticsJob#account_name}
	AccountName *string `field:"required" json:"accountName" yaml:"accountName"`
	// The account key for the Azure Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#account_key StreamAnalyticsJob#account_key}
	AccountKey *string `field:"optional" json:"accountKey" yaml:"accountKey"`
	// The authentication mode of the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#authentication_mode StreamAnalyticsJob#authentication_mode}
	AuthenticationMode *string `field:"optional" json:"authenticationMode" yaml:"authenticationMode"`
}

