// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vpnserverconfiguration


type VpnServerConfigurationAzureActiveDirectoryAuthentication struct {
	// The Audience which should be used for authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_server_configuration#audience VpnServerConfiguration#audience}
	Audience *string `field:"required" json:"audience" yaml:"audience"`
	// The Issuer which should be used for authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_server_configuration#issuer VpnServerConfiguration#issuer}
	Issuer *string `field:"required" json:"issuer" yaml:"issuer"`
	// The Tenant which should be used for authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_server_configuration#tenant VpnServerConfiguration#tenant}
	Tenant *string `field:"required" json:"tenant" yaml:"tenant"`
}

