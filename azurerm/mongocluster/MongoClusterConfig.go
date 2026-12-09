// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mongocluster

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MongoClusterConfig struct {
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
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#location MongoCluster#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name which should be used for the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#name MongoCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#resource_group_name MongoCluster#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The Password associated with the `administrator_username` for the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#administrator_password MongoCluster#administrator_password}
	AdministratorPassword *string `field:"optional" json:"administratorPassword" yaml:"administratorPassword"`
	// The administrator username of the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#administrator_username MongoCluster#administrator_username}
	AdministratorUsername *string `field:"optional" json:"administratorUsername" yaml:"administratorUsername"`
	// A list of allowed authentication modes for the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#authentication_methods MongoCluster#authentication_methods}
	AuthenticationMethods *[]*string `field:"optional" json:"authenticationMethods" yaml:"authenticationMethods"`
	// The compute tier to assign to the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#compute_tier MongoCluster#compute_tier}
	ComputeTier *string `field:"optional" json:"computeTier" yaml:"computeTier"`
	// Whether Cosmos DB network bypass is enabled for the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#cosmos_db_network_bypass_enabled MongoCluster#cosmos_db_network_bypass_enabled}
	CosmosDbNetworkBypassEnabled interface{} `field:"optional" json:"cosmosDbNetworkBypassEnabled" yaml:"cosmosDbNetworkBypassEnabled"`
	// The creation mode for the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#create_mode MongoCluster#create_mode}
	CreateMode *string `field:"optional" json:"createMode" yaml:"createMode"`
	// customer_managed_key block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#customer_managed_key MongoCluster#customer_managed_key}
	CustomerManagedKey *MongoClusterCustomerManagedKey `field:"optional" json:"customerManagedKey" yaml:"customerManagedKey"`
	// Whether the Data API for the MongoDB Cluster is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#data_api_mode_enabled MongoCluster#data_api_mode_enabled}
	DataApiModeEnabled interface{} `field:"optional" json:"dataApiModeEnabled" yaml:"dataApiModeEnabled"`
	// The high availability mode for the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#high_availability_mode MongoCluster#high_availability_mode}
	HighAvailabilityMode *string `field:"optional" json:"highAvailabilityMode" yaml:"highAvailabilityMode"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#id MongoCluster#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#identity MongoCluster#identity}
	Identity *MongoClusterIdentity `field:"optional" json:"identity" yaml:"identity"`
	// The preview features that can be enabled on the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#preview_features MongoCluster#preview_features}
	PreviewFeatures *[]*string `field:"optional" json:"previewFeatures" yaml:"previewFeatures"`
	// The Public Network Access setting for the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#public_network_access MongoCluster#public_network_access}
	PublicNetworkAccess *string `field:"optional" json:"publicNetworkAccess" yaml:"publicNetworkAccess"`
	// restore block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#restore MongoCluster#restore}
	Restore *MongoClusterRestore `field:"optional" json:"restore" yaml:"restore"`
	// The number of shards to provision on the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#shard_count MongoCluster#shard_count}
	ShardCount *float64 `field:"optional" json:"shardCount" yaml:"shardCount"`
	// The location of the source MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#source_location MongoCluster#source_location}
	SourceLocation *string `field:"optional" json:"sourceLocation" yaml:"sourceLocation"`
	// The ID of the replication source MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#source_server_id MongoCluster#source_server_id}
	SourceServerId *string `field:"optional" json:"sourceServerId" yaml:"sourceServerId"`
	// The size of the data disk space for the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#storage_size_in_gb MongoCluster#storage_size_in_gb}
	StorageSizeInGb *float64 `field:"optional" json:"storageSizeInGb" yaml:"storageSizeInGb"`
	// The storage type for the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#storage_type MongoCluster#storage_type}
	StorageType *string `field:"optional" json:"storageType" yaml:"storageType"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#tags MongoCluster#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#timeouts MongoCluster#timeouts}
	Timeouts *MongoClusterTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The version for the MongoDB Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mongo_cluster#version MongoCluster#version}
	Version *string `field:"optional" json:"version" yaml:"version"`
}

