// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rediscache


type RedisCacheRedisConfiguration struct {
	// Enable Microsoft Entra (AAD) authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#active_directory_authentication_enabled RedisCache#active_directory_authentication_enabled}
	ActiveDirectoryAuthenticationEnabled interface{} `field:"optional" json:"activeDirectoryAuthenticationEnabled" yaml:"activeDirectoryAuthenticationEnabled"`
	// Enable or disable AOF persistence for this Redis Cache.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#aof_backup_enabled RedisCache#aof_backup_enabled}
	AofBackupEnabled interface{} `field:"optional" json:"aofBackupEnabled" yaml:"aofBackupEnabled"`
	// First Storage Account connection string for AOF persistence.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#aof_storage_connection_string_0 RedisCache#aof_storage_connection_string_0}
	AofStorageConnectionString0 *string `field:"optional" json:"aofStorageConnectionString0" yaml:"aofStorageConnectionString0"`
	// Second Storage Account connection string for AOF persistence.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#aof_storage_connection_string_1 RedisCache#aof_storage_connection_string_1}
	AofStorageConnectionString1 *string `field:"optional" json:"aofStorageConnectionString1" yaml:"aofStorageConnectionString1"`
	// If set to `false`, the Redis instance will be accessible without authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#authentication_enabled RedisCache#authentication_enabled}
	AuthenticationEnabled interface{} `field:"optional" json:"authenticationEnabled" yaml:"authenticationEnabled"`
	// Preferred auth method to communicate to Storage Account used for data persistence.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#data_persistence_authentication_method RedisCache#data_persistence_authentication_method}
	DataPersistenceAuthenticationMethod *string `field:"optional" json:"dataPersistenceAuthenticationMethod" yaml:"dataPersistenceAuthenticationMethod"`
	// Value in megabytes reserved to accommodate for memory fragmentation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#maxfragmentationmemory_reserved RedisCache#maxfragmentationmemory_reserved}
	MaxfragmentationmemoryReserved *float64 `field:"optional" json:"maxfragmentationmemoryReserved" yaml:"maxfragmentationmemoryReserved"`
	// The max-memory delta for this Redis instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#maxmemory_delta RedisCache#maxmemory_delta}
	MaxmemoryDelta *float64 `field:"optional" json:"maxmemoryDelta" yaml:"maxmemoryDelta"`
	// How Redis will select what to remove when `maxmemory` is reached.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#maxmemory_policy RedisCache#maxmemory_policy}
	MaxmemoryPolicy *string `field:"optional" json:"maxmemoryPolicy" yaml:"maxmemoryPolicy"`
	// Value in megabytes reserved for non-cache usage e.g. failover.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#maxmemory_reserved RedisCache#maxmemory_reserved}
	MaxmemoryReserved *float64 `field:"optional" json:"maxmemoryReserved" yaml:"maxmemoryReserved"`
	// Keyspace notifications allows clients to subscribe to Pub/Sub channels to receive events affecting the Redis data set in some way.
	//
	// [Reference](https://redis.io/topics/notifications#configuration).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#notify_keyspace_events RedisCache#notify_keyspace_events}
	NotifyKeyspaceEvents *string `field:"optional" json:"notifyKeyspaceEvents" yaml:"notifyKeyspaceEvents"`
	// Whether Backup is Enabled. Only supported on Premium SKUs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#rdb_backup_enabled RedisCache#rdb_backup_enabled}
	RdbBackupEnabled interface{} `field:"optional" json:"rdbBackupEnabled" yaml:"rdbBackupEnabled"`
	// The Backup Frequency in Minutes. Only supported on Premium SKUs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#rdb_backup_frequency RedisCache#rdb_backup_frequency}
	RdbBackupFrequency *float64 `field:"optional" json:"rdbBackupFrequency" yaml:"rdbBackupFrequency"`
	// The maximum number of snapshots to create as a backup. Only supported for Premium SKUs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#rdb_backup_max_snapshot_count RedisCache#rdb_backup_max_snapshot_count}
	RdbBackupMaxSnapshotCount *float64 `field:"optional" json:"rdbBackupMaxSnapshotCount" yaml:"rdbBackupMaxSnapshotCount"`
	// The Connection String to the Storage Account. Only supported for Premium SKUs. In the format: `DefaultEndpointsProtocol=https;BlobEndpoint=${azurerm_storage_account.example.primary_blob_endpoint};AccountName=${azurerm_storage_account.example.name};AccountKey=${azurerm_storage_account.example.primary_access_key}`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#rdb_storage_connection_string RedisCache#rdb_storage_connection_string}
	RdbStorageConnectionString *string `field:"optional" json:"rdbStorageConnectionString" yaml:"rdbStorageConnectionString"`
	// The ID of the Subscription containing the Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redis_cache#storage_account_subscription_id RedisCache#storage_account_subscription_id}
	StorageAccountSubscriptionId *string `field:"optional" json:"storageAccountSubscriptionId" yaml:"storageAccountSubscriptionId"`
}

