// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rediscache

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type RedisCacheConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The size of the Redis Cache to deploy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#capacity RedisCache#capacity}
	Capacity *float64 `field:"required" json:"capacity" yaml:"capacity"`
	// The SKU family/pricing group to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#family RedisCache#family}
	Family *string `field:"required" json:"family" yaml:"family"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#location RedisCache#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Redis instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#name RedisCache#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#resource_group_name RedisCache#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The SKU of Redis to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#sku_name RedisCache#sku_name}
	SkuName *string `field:"required" json:"skuName" yaml:"skuName"`
	// Whether access key authentication is enabled. `active_directory_authentication_enabled` must be set to `true` to disable access key authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#access_keys_authentication_enabled RedisCache#access_keys_authentication_enabled}
	AccessKeysAuthenticationEnabled interface{} `field:"optional" json:"accessKeysAuthenticationEnabled" yaml:"accessKeysAuthenticationEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#id RedisCache#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#identity RedisCache#identity}
	Identity *RedisCacheIdentity `field:"optional" json:"identity" yaml:"identity"`
	// The minimum TLS version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#minimum_tls_version RedisCache#minimum_tls_version}
	MinimumTlsVersion *string `field:"optional" json:"minimumTlsVersion" yaml:"minimumTlsVersion"`
	// Enable the non-SSL port (6379) - disabled by default.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#non_ssl_port_enabled RedisCache#non_ssl_port_enabled}
	NonSslPortEnabled interface{} `field:"optional" json:"nonSslPortEnabled" yaml:"nonSslPortEnabled"`
	// patch_schedule block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#patch_schedule RedisCache#patch_schedule}
	PatchSchedule interface{} `field:"optional" json:"patchSchedule" yaml:"patchSchedule"`
	// The Static IP Address to assign to the Redis Cache when hosted inside the Virtual Network.
	//
	// This argument implies the use of `subnet_id`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#private_static_ip_address RedisCache#private_static_ip_address}
	PrivateStaticIpAddress *string `field:"optional" json:"privateStaticIpAddress" yaml:"privateStaticIpAddress"`
	// Whether public network access is allowed for this Redis Cache.
	//
	// `true` means this resource could be accessed by both public and Private Endpoint. `false` means only Private Endpoint access is allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#public_network_access_enabled RedisCache#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// redis_configuration block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#redis_configuration RedisCache#redis_configuration}
	RedisConfiguration *RedisCacheRedisConfiguration `field:"optional" json:"redisConfiguration" yaml:"redisConfiguration"`
	// Redis version. Only major version needed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#redis_version RedisCache#redis_version}
	RedisVersion *string `field:"optional" json:"redisVersion" yaml:"redisVersion"`
	// Amount of replicas to create per master for this Redis Cache.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#replicas_per_master RedisCache#replicas_per_master}
	ReplicasPerMaster *float64 `field:"optional" json:"replicasPerMaster" yaml:"replicasPerMaster"`
	// Amount of replicas to create per primary for this Redis Cache.
	//
	// If both `replicas_per_primary` and `replicas_per_master` are set, they need to be equal.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#replicas_per_primary RedisCache#replicas_per_primary}
	ReplicasPerPrimary *float64 `field:"optional" json:"replicasPerPrimary" yaml:"replicasPerPrimary"`
	// *Only available when using the Premium SKU* The number of Shards to create on the Redis Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#shard_count RedisCache#shard_count}
	ShardCount *float64 `field:"optional" json:"shardCount" yaml:"shardCount"`
	// *Only available when using the Premium SKU* The ID of the Subnet within which the Redis Cache should be deployed.
	//
	// This Subnet must only contain Azure Cache for Redis instances without any other type of resources.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#subnet_id RedisCache#subnet_id}
	SubnetId *string `field:"optional" json:"subnetId" yaml:"subnetId"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#tags RedisCache#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// A mapping of tenant settings to assign to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#tenant_settings RedisCache#tenant_settings}
	TenantSettings *map[string]*string `field:"optional" json:"tenantSettings" yaml:"tenantSettings"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#timeouts RedisCache#timeouts}
	Timeouts *RedisCacheTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// A set of availability zones to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#zones RedisCache#zones}
	Zones *[]*string `field:"optional" json:"zones" yaml:"zones"`
}

