// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package searchservice

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SearchServiceConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#location SearchService#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name which should be used for this Search Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#name SearchService#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#resource_group_name SearchService#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The SKU which should be used for this Search Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#sku SearchService#sku}
	Sku *string `field:"required" json:"sku" yaml:"sku"`
	// A list of inbound IPv4 addresses or CIDRs that are allowed to access the Search Service.
	//
	// If the incoming IP request is from an IP address which is not included in the `allowed_ips` it will be blocked by the Search Service's firewall.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#allowed_ips SearchService#allowed_ips}
	AllowedIps *[]*string `field:"optional" json:"allowedIps" yaml:"allowedIps"`
	// The response that the Search Service should return for requests that fail authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#authentication_failure_mode SearchService#authentication_failure_mode}
	AuthenticationFailureMode *string `field:"optional" json:"authenticationFailureMode" yaml:"authenticationFailureMode"`
	// Whether the Search Service should enforce that non-customer resources are encrypted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#customer_managed_key_enforcement_enabled SearchService#customer_managed_key_enforcement_enabled}
	CustomerManagedKeyEnforcementEnabled interface{} `field:"optional" json:"customerManagedKeyEnforcementEnabled" yaml:"customerManagedKeyEnforcementEnabled"`
	// The hosting mode, which allows for High Density partitions (that allow for up to 1000 indexes), should be supported.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#hosting_mode SearchService#hosting_mode}
	HostingMode *string `field:"optional" json:"hostingMode" yaml:"hostingMode"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#id SearchService#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#identity SearchService#identity}
	Identity *SearchServiceIdentity `field:"optional" json:"identity" yaml:"identity"`
	// Whether the Search Service allows authenticating using API Keys.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#local_authentication_enabled SearchService#local_authentication_enabled}
	LocalAuthenticationEnabled interface{} `field:"optional" json:"localAuthenticationEnabled" yaml:"localAuthenticationEnabled"`
	// Whether to allow trusted Azure services to access a network restricted Search Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#network_rule_bypass_option SearchService#network_rule_bypass_option}
	NetworkRuleBypassOption *string `field:"optional" json:"networkRuleBypassOption" yaml:"networkRuleBypassOption"`
	// The number of partitions which should be created.
	//
	// This field cannot be set when using a `free` SKU ([see the Microsoft documentation](https://learn.microsoft.com/azure/search/search-sku-tier)).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#partition_count SearchService#partition_count}
	PartitionCount *float64 `field:"optional" json:"partitionCount" yaml:"partitionCount"`
	// Whether Public Network Access is allowed for this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#public_network_access_enabled SearchService#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// The number of replicas which should be created for this Search Service.
	//
	// This field cannot be set when using a `free` SKU ([see the Microsoft documentation](https://learn.microsoft.com/azure/search/search-sku-tier)).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#replica_count SearchService#replica_count}
	ReplicaCount *float64 `field:"optional" json:"replicaCount" yaml:"replicaCount"`
	// The Semantic Search SKU which should be used for this Search Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#semantic_search_sku SearchService#semantic_search_sku}
	SemanticSearchSku *string `field:"optional" json:"semanticSearchSku" yaml:"semanticSearchSku"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#tags SearchService#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/search_service#timeouts SearchService#timeouts}
	Timeouts *SearchServiceTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

