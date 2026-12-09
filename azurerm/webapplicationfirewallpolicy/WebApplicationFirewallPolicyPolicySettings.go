// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package webapplicationfirewallpolicy


type WebApplicationFirewallPolicyPolicySettings struct {
	// Describes if the policy is in enabled state or disabled state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#enabled WebApplicationFirewallPolicy#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Whether the firewall should block a request with upload size greater than `file_upload_limit_in_mb`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#file_upload_enforcement WebApplicationFirewallPolicy#file_upload_enforcement}
	FileUploadEnforcement interface{} `field:"optional" json:"fileUploadEnforcement" yaml:"fileUploadEnforcement"`
	// The File Upload Limit in MB.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#file_upload_limit_in_mb WebApplicationFirewallPolicy#file_upload_limit_in_mb}
	FileUploadLimitInMb *float64 `field:"optional" json:"fileUploadLimitInMb" yaml:"fileUploadLimitInMb"`
	// The JavaScript challenge cookie validity lifetime in minutes. The user is challenged after the lifetime expires.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#js_challenge_cookie_expiration_in_minutes WebApplicationFirewallPolicy#js_challenge_cookie_expiration_in_minutes}
	JsChallengeCookieExpirationInMinutes *float64 `field:"optional" json:"jsChallengeCookieExpirationInMinutes" yaml:"jsChallengeCookieExpirationInMinutes"`
	// log_scrubbing block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#log_scrubbing WebApplicationFirewallPolicy#log_scrubbing}
	LogScrubbing *WebApplicationFirewallPolicyPolicySettingsLogScrubbing `field:"optional" json:"logScrubbing" yaml:"logScrubbing"`
	// The Maximum Request Body Size in KB.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#max_request_body_size_in_kb WebApplicationFirewallPolicy#max_request_body_size_in_kb}
	MaxRequestBodySizeInKb *float64 `field:"optional" json:"maxRequestBodySizeInKb" yaml:"maxRequestBodySizeInKb"`
	// Describes if it is in detection mode or prevention mode at the policy level.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#mode WebApplicationFirewallPolicy#mode}
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
	// Whether Request Body Inspection is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#request_body_check WebApplicationFirewallPolicy#request_body_check}
	RequestBodyCheck interface{} `field:"optional" json:"requestBodyCheck" yaml:"requestBodyCheck"`
	// Whether the firewall should block a request with body size greater than `max_request_body_size_in_kb`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#request_body_enforcement WebApplicationFirewallPolicy#request_body_enforcement}
	RequestBodyEnforcement interface{} `field:"optional" json:"requestBodyEnforcement" yaml:"requestBodyEnforcement"`
	// The maximum request body inspection limit in KB for the Web Application Firewall.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/web_application_firewall_policy#request_body_inspect_limit_in_kb WebApplicationFirewallPolicy#request_body_inspect_limit_in_kb}
	RequestBodyInspectLimitInKb *float64 `field:"optional" json:"requestBodyInspectLimitInKb" yaml:"requestBodyInspectLimitInKb"`
}

