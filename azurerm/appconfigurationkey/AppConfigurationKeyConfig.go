// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package appconfigurationkey

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AppConfigurationKeyConfig struct {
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
	// The ID of the App Configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#configuration_store_id AppConfigurationKey#configuration_store_id}
	ConfigurationStoreId *string `field:"required" json:"configurationStoreId" yaml:"configurationStoreId"`
	// The name of the App Configuration Key to create.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#key AppConfigurationKey#key}
	Key *string `field:"required" json:"key" yaml:"key"`
	// The content type of the App Configuration Key. This should only be set when type is set to `kv`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#content_type AppConfigurationKey#content_type}
	ContentType *string `field:"optional" json:"contentType" yaml:"contentType"`
	// The ETag of the key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#etag AppConfigurationKey#etag}
	Etag *string `field:"optional" json:"etag" yaml:"etag"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#id AppConfigurationKey#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The label of the App Configuration Key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#label AppConfigurationKey#label}
	Label *string `field:"optional" json:"label" yaml:"label"`
	// Whether this App Configuration Key should be Locked to prevent changes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#locked AppConfigurationKey#locked}
	Locked interface{} `field:"optional" json:"locked" yaml:"locked"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#tags AppConfigurationKey#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#timeouts AppConfigurationKey#timeouts}
	Timeouts *AppConfigurationKeyTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The type of the App Configuration Key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#type AppConfigurationKey#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
	// The value of the App Configuration Key. This should only be set when type is set to `kv`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#value AppConfigurationKey#value}
	Value *string `field:"optional" json:"value" yaml:"value"`
	// The ID of the vault secret this App Configuration Key refers to.
	//
	// This should only be set when `type` is set to `vault`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration_key#vault_key_reference AppConfigurationKey#vault_key_reference}
	VaultKeyReference *string `field:"optional" json:"vaultKeyReference" yaml:"vaultKeyReference"`
}

