// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewaySslProfile struct {
	// The name of the SSL Profile that is unique within this Application Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#name ApplicationGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The client authentication mode.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#client_authentication_mode ApplicationGateway#client_authentication_mode}
	ClientAuthenticationMode *string `field:"optional" json:"clientAuthenticationMode" yaml:"clientAuthenticationMode"`
	// ssl_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#ssl_policy ApplicationGateway#ssl_policy}
	SslPolicy *ApplicationGatewaySslProfileSslPolicy `field:"optional" json:"sslPolicy" yaml:"sslPolicy"`
	// The names of the Trusted Client Certificates that will be used to authenticate requests from clients.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#trusted_client_certificate_names ApplicationGateway#trusted_client_certificate_names}
	TrustedClientCertificateNames *[]*string `field:"optional" json:"trustedClientCertificateNames" yaml:"trustedClientCertificateNames"`
	// Whether client certificate issuer DN should be verified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#verify_client_certificate_issuer_dn ApplicationGateway#verify_client_certificate_issuer_dn}
	VerifyClientCertificateIssuerDn interface{} `field:"optional" json:"verifyClientCertificateIssuerDn" yaml:"verifyClientCertificateIssuerDn"`
	// The method to check client certificate revocation status.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#verify_client_certificate_revocation ApplicationGateway#verify_client_certificate_revocation}
	VerifyClientCertificateRevocation *string `field:"optional" json:"verifyClientCertificateRevocation" yaml:"verifyClientCertificateRevocation"`
}

