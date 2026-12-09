// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewaySslProfileSslPolicy struct {
	// A list of accepted cipher suites.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#cipher_suites ApplicationGateway#cipher_suites}
	CipherSuites *[]*string `field:"optional" json:"cipherSuites" yaml:"cipherSuites"`
	// A list of SSL Protocols which should be disabled on this Application Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#disabled_protocols ApplicationGateway#disabled_protocols}
	DisabledProtocols *[]*string `field:"optional" json:"disabledProtocols" yaml:"disabledProtocols"`
	// The minimal TLS version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#min_protocol_version ApplicationGateway#min_protocol_version}
	MinProtocolVersion *string `field:"optional" json:"minProtocolVersion" yaml:"minProtocolVersion"`
	// The Name of the Policy e.g. AppGwSslPolicy20170401S. Not compatible with `disabled_protocols`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#policy_name ApplicationGateway#policy_name}
	PolicyName *string `field:"optional" json:"policyName" yaml:"policyName"`
	// The Type of the Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#policy_type ApplicationGateway#policy_type}
	PolicyType *string `field:"optional" json:"policyType" yaml:"policyType"`
}

