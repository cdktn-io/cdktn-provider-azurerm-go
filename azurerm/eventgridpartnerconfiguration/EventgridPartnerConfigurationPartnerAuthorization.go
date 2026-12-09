// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventgridpartnerconfiguration


type EventgridPartnerConfigurationPartnerAuthorization struct {
	// Expiration time of the partner authorization.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_partner_configuration#authorization_expiration_time_in_utc EventgridPartnerConfiguration#authorization_expiration_time_in_utc}
	AuthorizationExpirationTimeInUtc *string `field:"optional" json:"authorizationExpirationTimeInUtc" yaml:"authorizationExpirationTimeInUtc"`
	// The name of a verified partner.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_partner_configuration#partner_name EventgridPartnerConfiguration#partner_name}
	PartnerName *string `field:"optional" json:"partnerName" yaml:"partnerName"`
	// The immutable ID of the corresponding partner registration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_partner_configuration#partner_registration_id EventgridPartnerConfiguration#partner_registration_id}
	PartnerRegistrationId *string `field:"optional" json:"partnerRegistrationId" yaml:"partnerRegistrationId"`
}

