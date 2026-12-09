// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudgateway


type SpringCloudGatewayLocalResponseCachePerInstance struct {
	// The maximum size of cache (10MB, 900KB, 1GB...) to determine if the cache needs to evict some entries.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#size SpringCloudGateway#size}
	Size *string `field:"optional" json:"size" yaml:"size"`
	// The time before a cached entry is expired (300s, 5m, 1h...).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway#time_to_live SpringCloudGateway#time_to_live}
	TimeToLive *string `field:"optional" json:"timeToLive" yaml:"timeToLive"`
}

