// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vpnserverconfiguration


type VpnServerConfigurationClientRevokedCertificate struct {
	// A name used to uniquely identify this certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_server_configuration#name VpnServerConfiguration#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Thumbprint of the Certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_server_configuration#thumbprint VpnServerConfiguration#thumbprint}
	Thumbprint *string `field:"required" json:"thumbprint" yaml:"thumbprint"`
}

