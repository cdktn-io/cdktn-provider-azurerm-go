// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkconnectionmonitor


type NetworkConnectionMonitorTestConfigurationHttpConfiguration struct {
	// The HTTP method for the HTTP request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_connection_monitor#method NetworkConnectionMonitor#method}
	Method *string `field:"optional" json:"method" yaml:"method"`
	// The path component of the URI. It only accepts the absolute path.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_connection_monitor#path NetworkConnectionMonitor#path}
	Path *string `field:"optional" json:"path" yaml:"path"`
	// The port for the HTTP connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_connection_monitor#port NetworkConnectionMonitor#port}
	Port *float64 `field:"optional" json:"port" yaml:"port"`
	// Whether HTTPS should be preferred over HTTP in cases where the choice is not explicit.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_connection_monitor#prefer_https NetworkConnectionMonitor#prefer_https}
	PreferHttps interface{} `field:"optional" json:"preferHttps" yaml:"preferHttps"`
	// request_header block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_connection_monitor#request_header NetworkConnectionMonitor#request_header}
	RequestHeader interface{} `field:"optional" json:"requestHeader" yaml:"requestHeader"`
	// The HTTP status codes to consider successful. For instance, `2xx`, `301-304` and `418`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_connection_monitor#valid_status_code_ranges NetworkConnectionMonitor#valid_status_code_ranges}
	ValidStatusCodeRanges *[]*string `field:"optional" json:"validStatusCodeRanges" yaml:"validStatusCodeRanges"`
}

