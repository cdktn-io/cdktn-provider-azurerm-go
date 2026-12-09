// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayProbe struct {
	// The interval between two consecutive probes in seconds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#interval ApplicationGateway#interval}
	Interval *float64 `field:"required" json:"interval" yaml:"interval"`
	// The name of the Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#name ApplicationGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The protocol used for this Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#protocol ApplicationGateway#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// The timeout in seconds used for this Probe, which indicates when a Probe becomes unhealthy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#timeout ApplicationGateway#timeout}
	Timeout *float64 `field:"required" json:"timeout" yaml:"timeout"`
	// The unhealthy threshold for this Probe, which indicates the amount of retries which should be attempted before a node is deemed unhealthy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#unhealthy_threshold ApplicationGateway#unhealthy_threshold}
	UnhealthyThreshold *float64 `field:"required" json:"unhealthyThreshold" yaml:"unhealthyThreshold"`
	// The hostname used for this Probe.
	//
	// If the Application Gateway is configured for a single site, by default the hostname should be specified as `127.0.0.1`, unless otherwise configured in a custom Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#host ApplicationGateway#host}
	Host *string `field:"optional" json:"host" yaml:"host"`
	// match block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#match ApplicationGateway#match}
	Match *ApplicationGatewayProbeMatch `field:"optional" json:"match" yaml:"match"`
	// The minimum number of servers that are always marked as healthy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#minimum_servers ApplicationGateway#minimum_servers}
	MinimumServers *float64 `field:"optional" json:"minimumServers" yaml:"minimumServers"`
	// The relative URL path of the Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#path ApplicationGateway#path}
	Path *string `field:"optional" json:"path" yaml:"path"`
	// Whether the host header should be picked from the backend HTTP settings.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#pick_host_name_from_backend_http_settings ApplicationGateway#pick_host_name_from_backend_http_settings}
	PickHostNameFromBackendHttpSettings interface{} `field:"optional" json:"pickHostNameFromBackendHttpSettings" yaml:"pickHostNameFromBackendHttpSettings"`
	// Custom port which will be used for probing the backend servers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#port ApplicationGateway#port}
	Port *float64 `field:"optional" json:"port" yaml:"port"`
	// Whether the proxy protocol header is enabled for this Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#proxy_protocol_header_enabled ApplicationGateway#proxy_protocol_header_enabled}
	ProxyProtocolHeaderEnabled interface{} `field:"optional" json:"proxyProtocolHeaderEnabled" yaml:"proxyProtocolHeaderEnabled"`
}

