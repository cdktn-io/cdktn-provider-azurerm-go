// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactorylinkedserviceodata


type DataFactoryLinkedServiceOdataBasicAuthentication struct {
	// The password associated with the username, which can be used to authenticate to the OData endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_linked_service_odata#password DataFactoryLinkedServiceOdata#password}
	Password *string `field:"required" json:"password" yaml:"password"`
	// The username which can be used to authenticate to the OData endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_linked_service_odata#username DataFactoryLinkedServiceOdata#username}
	Username *string `field:"required" json:"username" yaml:"username"`
}

