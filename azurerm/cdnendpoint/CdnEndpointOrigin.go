// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cdnendpoint


type CdnEndpointOrigin struct {
	// A string that determines the hostname/IP address of the origin server.
	//
	// This string can be a domain name, Storage Account endpoint, Web App endpoint, IPv4 address or IPv6 address.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#host_name CdnEndpoint#host_name}
	HostName *string `field:"required" json:"hostName" yaml:"hostName"`
	// The name of the origin.
	//
	// This is an arbitrary value. However, this value needs to be unique under the endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#name CdnEndpoint#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The HTTP port of the origin.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#http_port CdnEndpoint#http_port}
	HttpPort *float64 `field:"optional" json:"httpPort" yaml:"httpPort"`
	// The HTTPS port of the origin.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cdn_endpoint#https_port CdnEndpoint#https_port}
	HttpsPort *float64 `field:"optional" json:"httpsPort" yaml:"httpsPort"`
}

