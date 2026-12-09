// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package managedredis


type ManagedRedisDefaultDatabase struct {
	// Whether access key authentication is enabled for the database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_redis#access_keys_authentication_enabled ManagedRedis#access_keys_authentication_enabled}
	AccessKeysAuthenticationEnabled interface{} `field:"optional" json:"accessKeysAuthenticationEnabled" yaml:"accessKeysAuthenticationEnabled"`
	// Whether redis clients can connect using TLS-encrypted or plaintext redis protocols.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_redis#client_protocol ManagedRedis#client_protocol}
	ClientProtocol *string `field:"optional" json:"clientProtocol" yaml:"clientProtocol"`
	// Clustering policy specified at create time.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_redis#clustering_policy ManagedRedis#clustering_policy}
	ClusteringPolicy *string `field:"optional" json:"clusteringPolicy" yaml:"clusteringPolicy"`
	// The Redis eviction policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_redis#eviction_policy ManagedRedis#eviction_policy}
	EvictionPolicy *string `field:"optional" json:"evictionPolicy" yaml:"evictionPolicy"`
	// The name of the geo-replication group.
	//
	// If provided, a geo-replication group will be created for this database with itself as the only member. Use [`azurerm_managed_redis_geo_replication`](managed_redis_geo_replication.html) resource to manage group membership, linking and unlinking. All databases to be linked have to have the same group name. Refer to the [Managed Redis geo-replication documentation](https://learn.microsoft.com/azure/redis/how-to-active-geo-replication) for more information.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_redis#geo_replication_group_name ManagedRedis#geo_replication_group_name}
	GeoReplicationGroupName *string `field:"optional" json:"geoReplicationGroupName" yaml:"geoReplicationGroupName"`
	// module block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_redis#module ManagedRedis#module}
	Module interface{} `field:"optional" json:"module" yaml:"module"`
	// The frequency of Append Only File (AOF) backups.
	//
	// Providing this value implies AOF persistence method is enabled. Refer to [the persistence documentation](https://learn.microsoft.com/azure/redis/how-to-persistence) to learn more.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_redis#persistence_append_only_file_backup_frequency ManagedRedis#persistence_append_only_file_backup_frequency}
	PersistenceAppendOnlyFileBackupFrequency *string `field:"optional" json:"persistenceAppendOnlyFileBackupFrequency" yaml:"persistenceAppendOnlyFileBackupFrequency"`
	// The frequency of Redis Database (RDB) backups.
	//
	// Providing this value implies RDB persistence method is enabled. Refer to [the persistence documentation](https://learn.microsoft.com/azure/redis/how-to-persistence) to learn more.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_redis#persistence_redis_database_backup_frequency ManagedRedis#persistence_redis_database_backup_frequency}
	PersistenceRedisDatabaseBackupFrequency *string `field:"optional" json:"persistenceRedisDatabaseBackupFrequency" yaml:"persistenceRedisDatabaseBackupFrequency"`
}

