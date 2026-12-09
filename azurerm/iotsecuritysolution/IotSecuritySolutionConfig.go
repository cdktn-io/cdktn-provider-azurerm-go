// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iotsecuritysolution

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type IotSecuritySolutionConfig struct {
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
	// The Display Name for this Iot Security Solution.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#display_name IotSecuritySolution#display_name}
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// The IoT Hub resource IDs to which this Iot Security Solution is applied.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#iothub_ids IotSecuritySolution#iothub_ids}
	IothubIds *[]*string `field:"required" json:"iothubIds" yaml:"iothubIds"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#location IotSecuritySolution#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Iot Security Solution.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#name IotSecuritySolution#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#resource_group_name IotSecuritySolution#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// additional_workspace block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#additional_workspace IotSecuritySolution#additional_workspace}
	AdditionalWorkspace interface{} `field:"optional" json:"additionalWorkspace" yaml:"additionalWorkspace"`
	// A list of disabled data sources for the Iot Security Solution.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#disabled_data_sources IotSecuritySolution#disabled_data_sources}
	DisabledDataSources *[]*string `field:"optional" json:"disabledDataSources" yaml:"disabledDataSources"`
	// Whether the Iot Security Solution is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#enabled IotSecuritySolution#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// A list of data which is to be exported to the analytic workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#events_to_export IotSecuritySolution#events_to_export}
	EventsToExport *[]*string `field:"optional" json:"eventsToExport" yaml:"eventsToExport"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#id IotSecuritySolution#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The Log Analytics Workspace ID to which the security data will be sent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#log_analytics_workspace_id IotSecuritySolution#log_analytics_workspace_id}
	LogAnalyticsWorkspaceId *string `field:"optional" json:"logAnalyticsWorkspaceId" yaml:"logAnalyticsWorkspaceId"`
	// Whether IP addresses should be unmasked in the log.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#log_unmasked_ips_enabled IotSecuritySolution#log_unmasked_ips_enabled}
	LogUnmaskedIpsEnabled interface{} `field:"optional" json:"logUnmaskedIpsEnabled" yaml:"logUnmaskedIpsEnabled"`
	// An Azure Resource Graph query used to set the resources monitored.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#query_for_resources IotSecuritySolution#query_for_resources}
	QueryForResources *string `field:"optional" json:"queryForResources" yaml:"queryForResources"`
	// A list of subscription IDs on which the user defined resources query should be executed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#query_subscription_ids IotSecuritySolution#query_subscription_ids}
	QuerySubscriptionIds *[]*string `field:"optional" json:"querySubscriptionIds" yaml:"querySubscriptionIds"`
	// recommendations block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#recommendations IotSecuritySolution#recommendations}
	Recommendations *IotSecuritySolutionRecommendations `field:"optional" json:"recommendations" yaml:"recommendations"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#tags IotSecuritySolution#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#timeouts IotSecuritySolution#timeouts}
	Timeouts *IotSecuritySolutionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

