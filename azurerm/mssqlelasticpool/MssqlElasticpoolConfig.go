// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlelasticpool

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MssqlElasticpoolConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#location MssqlElasticpool#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the elastic pool. This needs to be globally unique.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#name MssqlElasticpool#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// per_database_settings block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#per_database_settings MssqlElasticpool#per_database_settings}
	PerDatabaseSettings *MssqlElasticpoolPerDatabaseSettings `field:"required" json:"perDatabaseSettings" yaml:"perDatabaseSettings"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#resource_group_name MssqlElasticpool#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The name of the SQL Server on which to create the elastic pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#server_name MssqlElasticpool#server_name}
	ServerName *string `field:"required" json:"serverName" yaml:"serverName"`
	// sku block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#sku MssqlElasticpool#sku}
	Sku *MssqlElasticpoolSku `field:"required" json:"sku" yaml:"sku"`
	// The type of enclave to be used by the elastic pool.
	//
	// When `enclave_type` is not specified (e.g., the default) enclaves are not enabled on the elastic pool. Once enabled (e.g., by specifying `Default` or `VBS`) removing the `enclave_type` field from the configuration file will force the creation of a new resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#enclave_type MssqlElasticpool#enclave_type}
	EnclaveType *string `field:"optional" json:"enclaveType" yaml:"enclaveType"`
	// The number of high availability replicas for the elastic pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#high_availability_replica_count MssqlElasticpool#high_availability_replica_count}
	HighAvailabilityReplicaCount *float64 `field:"optional" json:"highAvailabilityReplicaCount" yaml:"highAvailabilityReplicaCount"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#id MssqlElasticpool#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The license type applied to this database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#license_type MssqlElasticpool#license_type}
	LicenseType *string `field:"optional" json:"licenseType" yaml:"licenseType"`
	// The name of the Public Maintenance Configuration window to apply to the elastic pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#maintenance_configuration_name MssqlElasticpool#maintenance_configuration_name}
	MaintenanceConfigurationName *string `field:"optional" json:"maintenanceConfigurationName" yaml:"maintenanceConfigurationName"`
	// The max data size of the elastic pool in bytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#max_size_bytes MssqlElasticpool#max_size_bytes}
	MaxSizeBytes *float64 `field:"optional" json:"maxSizeBytes" yaml:"maxSizeBytes"`
	// The max data size of the elastic pool in gigabytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#max_size_gb MssqlElasticpool#max_size_gb}
	MaxSizeGb *float64 `field:"optional" json:"maxSizeGb" yaml:"maxSizeGb"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#tags MssqlElasticpool#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#timeouts MssqlElasticpool#timeouts}
	Timeouts *MssqlElasticpoolTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// Whether this elastic pool is zone redundant.
	//
	// `tier` needs to be `Premium` for `DTU` based or `BusinessCritical` for `vCore` based `sku`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_elasticpool#zone_redundant MssqlElasticpool#zone_redundant}
	ZoneRedundant interface{} `field:"optional" json:"zoneRedundant" yaml:"zoneRedundant"`
}

