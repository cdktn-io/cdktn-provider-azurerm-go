// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayProbeMatch struct {
	// A list of allowed status codes for this Health Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#status_code ApplicationGateway#status_code}
	StatusCode *[]*string `field:"required" json:"statusCode" yaml:"statusCode"`
	// A snippet from the Response Body which must be present in the Response.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#body ApplicationGateway#body}
	Body *string `field:"optional" json:"body" yaml:"body"`
}

