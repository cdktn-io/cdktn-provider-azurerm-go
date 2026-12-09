// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dnszone


type DnsZoneSoaRecord struct {
	// The email contact for the SOA record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_zone#email DnsZone#email}
	Email *string `field:"required" json:"email" yaml:"email"`
	// The expire time for the SOA record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_zone#expire_time DnsZone#expire_time}
	ExpireTime *float64 `field:"optional" json:"expireTime" yaml:"expireTime"`
	// The minimum Time To Live for the SOA record.
	//
	// By convention, it is used to determine the negative caching duration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_zone#minimum_ttl DnsZone#minimum_ttl}
	MinimumTtl *float64 `field:"optional" json:"minimumTtl" yaml:"minimumTtl"`
	// The refresh time for the SOA record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_zone#refresh_time DnsZone#refresh_time}
	RefreshTime *float64 `field:"optional" json:"refreshTime" yaml:"refreshTime"`
	// The retry time for the SOA record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_zone#retry_time DnsZone#retry_time}
	RetryTime *float64 `field:"optional" json:"retryTime" yaml:"retryTime"`
	// The serial number for the SOA record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_zone#serial_number DnsZone#serial_number}
	SerialNumber *float64 `field:"optional" json:"serialNumber" yaml:"serialNumber"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_zone#tags DnsZone#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// The Time To Live of the SOA Record in seconds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dns_zone#ttl DnsZone#ttl}
	Ttl *float64 `field:"optional" json:"ttl" yaml:"ttl"`
}

