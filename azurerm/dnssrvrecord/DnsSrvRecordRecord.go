// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dnssrvrecord


type DnsSrvRecordRecord struct {
	// Port the service is listening on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_srv_record#port DnsSrvRecord#port}
	Port *float64 `field:"required" json:"port" yaml:"port"`
	// Priority of the SRV record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_srv_record#priority DnsSrvRecord#priority}
	Priority *float64 `field:"required" json:"priority" yaml:"priority"`
	// FQDN of the service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_srv_record#target DnsSrvRecord#target}
	Target *string `field:"required" json:"target" yaml:"target"`
	// Weight of the SRV record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_srv_record#weight DnsSrvRecord#weight}
	Weight *float64 `field:"required" json:"weight" yaml:"weight"`
}

