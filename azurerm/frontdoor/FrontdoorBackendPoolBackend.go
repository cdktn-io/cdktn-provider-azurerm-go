// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package frontdoor


type FrontdoorBackendPoolBackend struct {
	// Location of the backend (IP address or FQDN).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#address Frontdoor#address}
	Address *string `field:"required" json:"address" yaml:"address"`
	// The value to use as the host header sent to the backend.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#host_header Frontdoor#host_header}
	HostHeader *string `field:"required" json:"hostHeader" yaml:"hostHeader"`
	// The HTTP TCP port number.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#http_port Frontdoor#http_port}
	HttpPort *float64 `field:"required" json:"httpPort" yaml:"httpPort"`
	// The HTTPS TCP port number.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#https_port Frontdoor#https_port}
	HttpsPort *float64 `field:"required" json:"httpsPort" yaml:"httpsPort"`
	// Whether the backend is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#enabled Frontdoor#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Priority to use for load balancing.
	//
	// Higher priorities will not be used for load balancing if any lower priority backend is healthy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#priority Frontdoor#priority}
	Priority *float64 `field:"optional" json:"priority" yaml:"priority"`
	// Weight of this endpoint for load balancing purposes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor#weight Frontdoor#weight}
	Weight *float64 `field:"optional" json:"weight" yaml:"weight"`
}

