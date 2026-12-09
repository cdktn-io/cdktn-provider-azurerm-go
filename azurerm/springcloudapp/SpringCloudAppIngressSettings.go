// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudapp


type SpringCloudAppIngressSettings struct {
	// How ingress should communicate with this app backend service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_app#backend_protocol SpringCloudApp#backend_protocol}
	BackendProtocol *string `field:"optional" json:"backendProtocol" yaml:"backendProtocol"`
	// The ingress read time out in seconds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_app#read_timeout_in_seconds SpringCloudApp#read_timeout_in_seconds}
	ReadTimeoutInSeconds *float64 `field:"optional" json:"readTimeoutInSeconds" yaml:"readTimeoutInSeconds"`
	// The ingress send time out in seconds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_app#send_timeout_in_seconds SpringCloudApp#send_timeout_in_seconds}
	SendTimeoutInSeconds *float64 `field:"optional" json:"sendTimeoutInSeconds" yaml:"sendTimeoutInSeconds"`
	// The type of the affinity, set this to `Cookie` to enable session affinity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_app#session_affinity SpringCloudApp#session_affinity}
	SessionAffinity *string `field:"optional" json:"sessionAffinity" yaml:"sessionAffinity"`
	// The time in seconds until the cookie expires.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_app#session_cookie_max_age SpringCloudApp#session_cookie_max_age}
	SessionCookieMaxAge *float64 `field:"optional" json:"sessionCookieMaxAge" yaml:"sessionCookieMaxAge"`
}

