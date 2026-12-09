// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudgateway


type SpringCloudGatewayClientAuthorization struct {
	// The Spring Cloud Certificate IDs of the Spring Cloud Gateway.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#certificate_ids SpringCloudGateway#certificate_ids}
	CertificateIds *[]*string `field:"optional" json:"certificateIds" yaml:"certificateIds"`
	// Whether the client certificate verification is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#verification_enabled SpringCloudGateway#verification_enabled}
	VerificationEnabled interface{} `field:"optional" json:"verificationEnabled" yaml:"verificationEnabled"`
}

