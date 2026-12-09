// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dnsmxrecord


type DnsMxRecordRecord struct {
	// The mail server responsible for the domain covered by the MX record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_mx_record#exchange DnsMxRecord#exchange}
	Exchange *string `field:"required" json:"exchange" yaml:"exchange"`
	// String representing the `preference` value of the MX records. Records with lower preference value take priority.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_mx_record#preference DnsMxRecord#preference}
	Preference *string `field:"required" json:"preference" yaml:"preference"`
}

