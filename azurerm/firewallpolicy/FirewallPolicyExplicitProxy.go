// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package firewallpolicy


type FirewallPolicyExplicitProxy struct {
	// Whether the explicit proxy is enabled for this Firewall Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#enabled FirewallPolicy#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Whether the pac file port and URL need to be provided.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#enable_pac_file FirewallPolicy#enable_pac_file}
	EnablePacFile interface{} `field:"optional" json:"enablePacFile" yaml:"enablePacFile"`
	// The port number for explicit HTTP protocol.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#http_port FirewallPolicy#http_port}
	HttpPort *float64 `field:"optional" json:"httpPort" yaml:"httpPort"`
	// The port number for explicit proxy HTTPS protocol.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#https_port FirewallPolicy#https_port}
	HttpsPort *float64 `field:"optional" json:"httpsPort" yaml:"httpsPort"`
	// A SAS URL for PAC file.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#pac_file FirewallPolicy#pac_file}
	PacFile *string `field:"optional" json:"pacFile" yaml:"pacFile"`
	// A port number for firewall to serve PAC file.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/firewall_policy#pac_file_port FirewallPolicy#pac_file_port}
	PacFilePort *float64 `field:"optional" json:"pacFilePort" yaml:"pacFilePort"`
}

