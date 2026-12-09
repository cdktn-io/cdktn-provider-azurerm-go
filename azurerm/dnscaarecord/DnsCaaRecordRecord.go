// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dnscaarecord


type DnsCaaRecordRecord struct {
	// Extensible CAA flags, currently only 1 is implemented to set the issuer critical flag.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_caa_record#flags DnsCaaRecord#flags}
	Flags *float64 `field:"required" json:"flags" yaml:"flags"`
	// A property tag, options are `issue`, `issuewild`, `iodef`, and `contactemail`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_caa_record#tag DnsCaaRecord#tag}
	Tag *string `field:"required" json:"tag" yaml:"tag"`
	// A property value such as a registrar domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_caa_record#value DnsCaaRecord#value}
	Value *string `field:"required" json:"value" yaml:"value"`
}

