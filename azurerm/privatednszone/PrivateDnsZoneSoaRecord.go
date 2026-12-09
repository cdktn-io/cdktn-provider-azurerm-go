// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package privatednszone


type PrivateDnsZoneSoaRecord struct {
	// The email contact for the SOA record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_dns_zone#email PrivateDnsZone#email}
	Email *string `field:"required" json:"email" yaml:"email"`
	// The expire time for the SOA record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_dns_zone#expire_time PrivateDnsZone#expire_time}
	ExpireTime *float64 `field:"optional" json:"expireTime" yaml:"expireTime"`
	// The minimum Time To Live for the SOA record.
	//
	// By convention, it is used to determine the negative caching duration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_dns_zone#minimum_ttl PrivateDnsZone#minimum_ttl}
	MinimumTtl *float64 `field:"optional" json:"minimumTtl" yaml:"minimumTtl"`
	// The refresh time for the SOA record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_dns_zone#refresh_time PrivateDnsZone#refresh_time}
	RefreshTime *float64 `field:"optional" json:"refreshTime" yaml:"refreshTime"`
	// The retry time for the SOA record.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_dns_zone#retry_time PrivateDnsZone#retry_time}
	RetryTime *float64 `field:"optional" json:"retryTime" yaml:"retryTime"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_dns_zone#tags PrivateDnsZone#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// The Time To Live of the SOA Record in seconds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_dns_zone#ttl PrivateDnsZone#ttl}
	Ttl *float64 `field:"optional" json:"ttl" yaml:"ttl"`
}

