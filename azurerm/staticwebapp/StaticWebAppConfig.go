// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package staticwebapp

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StaticWebAppConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#location StaticWebApp#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name which should be used for this Static Web App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#name StaticWebApp#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#resource_group_name StaticWebApp#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// A key-value pair of App Settings.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#app_settings StaticWebApp#app_settings}
	AppSettings *map[string]*string `field:"optional" json:"appSettings" yaml:"appSettings"`
	// basic_auth block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#basic_auth StaticWebApp#basic_auth}
	BasicAuth *StaticWebAppBasicAuth `field:"optional" json:"basicAuth" yaml:"basicAuth"`
	// Whether changes to the configuration file should be permitted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#configuration_file_changes_enabled StaticWebApp#configuration_file_changes_enabled}
	ConfigurationFileChangesEnabled interface{} `field:"optional" json:"configurationFileChangesEnabled" yaml:"configurationFileChangesEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#id StaticWebApp#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#identity StaticWebApp#identity}
	Identity *StaticWebAppIdentity `field:"optional" json:"identity" yaml:"identity"`
	// Whether Preview (Staging) environments are enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#preview_environments_enabled StaticWebApp#preview_environments_enabled}
	PreviewEnvironmentsEnabled interface{} `field:"optional" json:"previewEnvironmentsEnabled" yaml:"previewEnvironmentsEnabled"`
	// Whether public network access should be enabled for the Static Web App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#public_network_access_enabled StaticWebApp#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// Repository branch to use for the Static Web App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#repository_branch StaticWebApp#repository_branch}
	RepositoryBranch *string `field:"optional" json:"repositoryBranch" yaml:"repositoryBranch"`
	// Repository Token with `admin` privileges to use for the Static Web App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#repository_token StaticWebApp#repository_token}
	RepositoryToken *string `field:"optional" json:"repositoryToken" yaml:"repositoryToken"`
	// Repository URL to use for the Static Web App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#repository_url StaticWebApp#repository_url}
	RepositoryUrl *string `field:"optional" json:"repositoryUrl" yaml:"repositoryUrl"`
	// The SKU size of the Static Web App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#sku_size StaticWebApp#sku_size}
	SkuSize *string `field:"optional" json:"skuSize" yaml:"skuSize"`
	// The SKU tier of the Static Web App.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#sku_tier StaticWebApp#sku_tier}
	SkuTier *string `field:"optional" json:"skuTier" yaml:"skuTier"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#tags StaticWebApp#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/static_web_app#timeouts StaticWebApp#timeouts}
	Timeouts *StaticWebAppTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

