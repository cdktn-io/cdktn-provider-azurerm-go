// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dnstxtrecord


type DnsTxtRecordRecord struct {
	// The value of the record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_txt_record#value DnsTxtRecord#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

