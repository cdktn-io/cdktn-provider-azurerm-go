// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package privatednsmxrecord


type PrivateDnsMxRecordRecord struct {
	// The FQDN of the exchange the MX record points to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_dns_mx_record#exchange PrivateDnsMxRecord#exchange}
	Exchange *string `field:"required" json:"exchange" yaml:"exchange"`
	// The preference of the MX record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_dns_mx_record#preference PrivateDnsMxRecord#preference}
	Preference *float64 `field:"required" json:"preference" yaml:"preference"`
}

