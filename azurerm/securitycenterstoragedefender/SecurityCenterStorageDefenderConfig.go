// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securitycenterstoragedefender

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SecurityCenterStorageDefenderConfig struct {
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
	// The ID of the Storage Account the defender applied to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_storage_defender#storage_account_id SecurityCenterStorageDefender#storage_account_id}
	StorageAccountId *string `field:"required" json:"storageAccountId" yaml:"storageAccountId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_storage_defender#id SecurityCenterStorageDefender#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The max GB to be scanned per Month.
	//
	// Omit this property or set to `-1` if no capping is needed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_storage_defender#malware_scanning_on_upload_cap_gb_per_month SecurityCenterStorageDefender#malware_scanning_on_upload_cap_gb_per_month}
	MalwareScanningOnUploadCapGbPerMonth *float64 `field:"optional" json:"malwareScanningOnUploadCapGbPerMonth" yaml:"malwareScanningOnUploadCapGbPerMonth"`
	// Whether On Upload malware scanning should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_storage_defender#malware_scanning_on_upload_enabled SecurityCenterStorageDefender#malware_scanning_on_upload_enabled}
	MalwareScanningOnUploadEnabled interface{} `field:"optional" json:"malwareScanningOnUploadEnabled" yaml:"malwareScanningOnUploadEnabled"`
	// Whether the settings defined for this Storage Account should override the settings defined for the subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_storage_defender#override_subscription_settings_enabled SecurityCenterStorageDefender#override_subscription_settings_enabled}
	OverrideSubscriptionSettingsEnabled interface{} `field:"optional" json:"overrideSubscriptionSettingsEnabled" yaml:"overrideSubscriptionSettingsEnabled"`
	// The ID of the Event Grid Topic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_storage_defender#scan_results_event_grid_topic_id SecurityCenterStorageDefender#scan_results_event_grid_topic_id}
	ScanResultsEventGridTopicId *string `field:"optional" json:"scanResultsEventGridTopicId" yaml:"scanResultsEventGridTopicId"`
	// Whether Sensitive Data Discovery should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_storage_defender#sensitive_data_discovery_enabled SecurityCenterStorageDefender#sensitive_data_discovery_enabled}
	SensitiveDataDiscoveryEnabled interface{} `field:"optional" json:"sensitiveDataDiscoveryEnabled" yaml:"sensitiveDataDiscoveryEnabled"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_storage_defender#timeouts SecurityCenterStorageDefender#timeouts}
	Timeouts *SecurityCenterStorageDefenderTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

