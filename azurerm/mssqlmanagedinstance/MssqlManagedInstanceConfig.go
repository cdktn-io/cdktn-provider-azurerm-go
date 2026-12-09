// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlmanagedinstance

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MssqlManagedInstanceConfig struct {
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
	// What type of license the Managed Instance will use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#license_type MssqlManagedInstance#license_type}
	LicenseType *string `field:"required" json:"licenseType" yaml:"licenseType"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#location MssqlManagedInstance#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the SQL Managed Instance. This needs to be globally unique within Azure.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#name MssqlManagedInstance#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#resource_group_name MssqlManagedInstance#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The SKU Name for the SQL Managed Instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#sku_name MssqlManagedInstance#sku_name}
	SkuName *string `field:"required" json:"skuName" yaml:"skuName"`
	// Maximum storage space for the SQL Managed instance. This should be a multiple of 32 (GB).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#storage_size_in_gb MssqlManagedInstance#storage_size_in_gb}
	StorageSizeInGb *float64 `field:"required" json:"storageSizeInGb" yaml:"storageSizeInGb"`
	// The subnet resource ID that the SQL Managed Instance will be associated with.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#subnet_id MssqlManagedInstance#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
	// Number of cores that should be assigned to the SQL Managed Instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#vcores MssqlManagedInstance#vcores}
	Vcores *float64 `field:"required" json:"vcores" yaml:"vcores"`
	// The administrator login name for the new SQL Managed Instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#administrator_login MssqlManagedInstance#administrator_login}
	AdministratorLogin *string `field:"optional" json:"administratorLogin" yaml:"administratorLogin"`
	// The password associated with the `administrator_login` user. Needs to comply with Azure's [Password Policy](https://msdn.microsoft.com/library/ms161959.aspx).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#administrator_login_password MssqlManagedInstance#administrator_login_password}
	AdministratorLoginPassword *string `field:"optional" json:"administratorLoginPassword" yaml:"administratorLoginPassword"`
	// azure_active_directory_administrator block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#azure_active_directory_administrator MssqlManagedInstance#azure_active_directory_administrator}
	AzureActiveDirectoryAdministrator *MssqlManagedInstanceAzureActiveDirectoryAdministrator `field:"optional" json:"azureActiveDirectoryAdministrator" yaml:"azureActiveDirectoryAdministrator"`
	// How the SQL Managed Instance will be collated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#collation MssqlManagedInstance#collation}
	Collation *string `field:"optional" json:"collation" yaml:"collation"`
	// The internal format of the SQL Managed Instance databases specific to the SQL engine version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#database_format MssqlManagedInstance#database_format}
	DatabaseFormat *string `field:"optional" json:"databaseFormat" yaml:"databaseFormat"`
	// The ID of the SQL Managed Instance which will share the DNS zone.
	//
	// This is a prerequisite for creating an `azurerm_mssql_managed_instance_failover_group`. Setting this after creation forces a new resource to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#dns_zone_partner_id MssqlManagedInstance#dns_zone_partner_id}
	DnsZonePartnerId *string `field:"optional" json:"dnsZonePartnerId" yaml:"dnsZonePartnerId"`
	// Whether the SQL Managed Instance should use the Next-gen General Purpose service tier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#general_purpose_v2_enabled MssqlManagedInstance#general_purpose_v2_enabled}
	GeneralPurposeV2Enabled interface{} `field:"optional" json:"generalPurposeV2Enabled" yaml:"generalPurposeV2Enabled"`
	// The hybrid secondary usage for disaster recovery of the SQL Managed Instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#hybrid_secondary_usage MssqlManagedInstance#hybrid_secondary_usage}
	HybridSecondaryUsage *string `field:"optional" json:"hybridSecondaryUsage" yaml:"hybridSecondaryUsage"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#id MssqlManagedInstance#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#identity MssqlManagedInstance#identity}
	Identity *MssqlManagedInstanceIdentity `field:"optional" json:"identity" yaml:"identity"`
	// The name of the Public Maintenance Configuration window to apply to the SQL Managed Instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#maintenance_configuration_name MssqlManagedInstance#maintenance_configuration_name}
	MaintenanceConfigurationName *string `field:"optional" json:"maintenanceConfigurationName" yaml:"maintenanceConfigurationName"`
	// The Minimum TLS Version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#minimum_tls_version MssqlManagedInstance#minimum_tls_version}
	MinimumTlsVersion *string `field:"optional" json:"minimumTlsVersion" yaml:"minimumTlsVersion"`
	// How the SQL Managed Instance will be accessed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#proxy_override MssqlManagedInstance#proxy_override}
	ProxyOverride *string `field:"optional" json:"proxyOverride" yaml:"proxyOverride"`
	// Whether the public data endpoint is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#public_data_endpoint_enabled MssqlManagedInstance#public_data_endpoint_enabled}
	PublicDataEndpointEnabled interface{} `field:"optional" json:"publicDataEndpointEnabled" yaml:"publicDataEndpointEnabled"`
	// The Service Principal type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#service_principal_type MssqlManagedInstance#service_principal_type}
	ServicePrincipalType *string `field:"optional" json:"servicePrincipalType" yaml:"servicePrincipalType"`
	// The Storage Account type used to store backups for this database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#storage_account_type MssqlManagedInstance#storage_account_type}
	StorageAccountType *string `field:"optional" json:"storageAccountType" yaml:"storageAccountType"`
	// The storage IOPS for the SQL Managed Instance. This can only be specified when `general_purpose_v2_enabled` is `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#storage_iops MssqlManagedInstance#storage_iops}
	StorageIops *float64 `field:"optional" json:"storageIops" yaml:"storageIops"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#tags MssqlManagedInstance#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#timeouts MssqlManagedInstance#timeouts}
	Timeouts *MssqlManagedInstanceTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The TimeZone ID that the SQL Managed Instance will be operating in.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#timezone_id MssqlManagedInstance#timezone_id}
	TimezoneId *string `field:"optional" json:"timezoneId" yaml:"timezoneId"`
	// Whether the SQL Managed Instance is zone redundant.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance#zone_redundant_enabled MssqlManagedInstance#zone_redundant_enabled}
	ZoneRedundantEnabled interface{} `field:"optional" json:"zoneRedundantEnabled" yaml:"zoneRedundantEnabled"`
}

