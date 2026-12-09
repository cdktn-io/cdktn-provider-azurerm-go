// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kustocluster

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type KustoClusterConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#location KustoCluster#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Kusto Cluster to create. Only lowercase Alphanumeric characters allowed, starting with a letter.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#name KustoCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#resource_group_name KustoCluster#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// sku block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#sku KustoCluster#sku}
	Sku *KustoClusterSku `field:"required" json:"sku" yaml:"sku"`
	// List of allowed FQDNs (Fully Qualified Domain Name) for egress from Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#allowed_fqdns KustoCluster#allowed_fqdns}
	AllowedFqdns *[]*string `field:"optional" json:"allowedFqdns" yaml:"allowedFqdns"`
	// The list of IPs in the format of CIDR allowed to connect to the cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#allowed_ip_ranges KustoCluster#allowed_ip_ranges}
	AllowedIpRanges *[]*string `field:"optional" json:"allowedIpRanges" yaml:"allowedIpRanges"`
	// Whether the cluster could be automatically stopped (due to lack of data or no activity for many days).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#auto_stop_enabled KustoCluster#auto_stop_enabled}
	AutoStopEnabled interface{} `field:"optional" json:"autoStopEnabled" yaml:"autoStopEnabled"`
	// Whether the cluster's disks are encrypted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#disk_encryption_enabled KustoCluster#disk_encryption_enabled}
	DiskEncryptionEnabled interface{} `field:"optional" json:"diskEncryptionEnabled" yaml:"diskEncryptionEnabled"`
	// Whether the cluster's double encryption is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#double_encryption_enabled KustoCluster#double_encryption_enabled}
	DoubleEncryptionEnabled interface{} `field:"optional" json:"doubleEncryptionEnabled" yaml:"doubleEncryptionEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#id KustoCluster#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#identity KustoCluster#identity}
	Identity *KustoClusterIdentity `field:"optional" json:"identity" yaml:"identity"`
	// language_extension block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#language_extension KustoCluster#language_extension}
	LanguageExtension interface{} `field:"optional" json:"languageExtension" yaml:"languageExtension"`
	// optimized_auto_scale block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#optimized_auto_scale KustoCluster#optimized_auto_scale}
	OptimizedAutoScale *KustoClusterOptimizedAutoScale `field:"optional" json:"optimizedAutoScale" yaml:"optimizedAutoScale"`
	// Whether to restrict outbound network access.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#outbound_network_access_restricted KustoCluster#outbound_network_access_restricted}
	OutboundNetworkAccessRestricted interface{} `field:"optional" json:"outboundNetworkAccessRestricted" yaml:"outboundNetworkAccessRestricted"`
	// What public IP type to create - IPv4 (default), or DualStack (both IPv4 and IPv6).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#public_ip_type KustoCluster#public_ip_type}
	PublicIpType *string `field:"optional" json:"publicIpType" yaml:"publicIpType"`
	// Whether the public network access is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#public_network_access_enabled KustoCluster#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// Whether the purge operations are enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#purge_enabled KustoCluster#purge_enabled}
	PurgeEnabled interface{} `field:"optional" json:"purgeEnabled" yaml:"purgeEnabled"`
	// Whether the streaming ingest is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#streaming_ingestion_enabled KustoCluster#streaming_ingestion_enabled}
	StreamingIngestionEnabled interface{} `field:"optional" json:"streamingIngestionEnabled" yaml:"streamingIngestionEnabled"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#tags KustoCluster#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#timeouts KustoCluster#timeouts}
	Timeouts *KustoClusterTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// A list of tenant IDs that are trusted by the cluster.
	//
	// Use `trusted_external_tenants = ["*"]` to explicitly allow all other tenants, `trusted_external_tenants = ["MyTenantOnly"]` for only your tenant or `trusted_external_tenants = ["<tenantId1>", "<tenantIdx>"]` to allow specific other tenants.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#trusted_external_tenants KustoCluster#trusted_external_tenants}
	TrustedExternalTenants *[]*string `field:"optional" json:"trustedExternalTenants" yaml:"trustedExternalTenants"`
	// A set of availability zones to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_cluster#zones KustoCluster#zones}
	Zones *[]*string `field:"optional" json:"zones" yaml:"zones"`
}

