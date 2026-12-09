// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitormetricalert

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MonitorMetricAlertConfig struct {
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
	// The name of the Metric Alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#name MonitorMetricAlert#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#resource_group_name MonitorMetricAlert#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// A set of strings of resource IDs at which the metric criteria should be applied.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#scopes MonitorMetricAlert#scopes}
	Scopes *[]*string `field:"required" json:"scopes" yaml:"scopes"`
	// action block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#action MonitorMetricAlert#action}
	Action interface{} `field:"optional" json:"action" yaml:"action"`
	// application_insights_web_test_location_availability_criteria block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#application_insights_web_test_location_availability_criteria MonitorMetricAlert#application_insights_web_test_location_availability_criteria}
	ApplicationInsightsWebTestLocationAvailabilityCriteria *MonitorMetricAlertApplicationInsightsWebTestLocationAvailabilityCriteria `field:"optional" json:"applicationInsightsWebTestLocationAvailabilityCriteria" yaml:"applicationInsightsWebTestLocationAvailabilityCriteria"`
	// Whether the alerts in this Metric Alert should be auto resolved.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#auto_mitigate MonitorMetricAlert#auto_mitigate}
	AutoMitigate interface{} `field:"optional" json:"autoMitigate" yaml:"autoMitigate"`
	// criteria block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#criteria MonitorMetricAlert#criteria}
	Criteria interface{} `field:"optional" json:"criteria" yaml:"criteria"`
	// The description of this Metric Alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#description MonitorMetricAlert#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// dynamic_criteria block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#dynamic_criteria MonitorMetricAlert#dynamic_criteria}
	DynamicCriteria *MonitorMetricAlertDynamicCriteria `field:"optional" json:"dynamicCriteria" yaml:"dynamicCriteria"`
	// Whether this Metric Alert should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#enabled MonitorMetricAlert#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The evaluation frequency of this Metric Alert, represented in ISO 8601 duration format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#frequency MonitorMetricAlert#frequency}
	Frequency *string `field:"optional" json:"frequency" yaml:"frequency"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#id MonitorMetricAlert#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The severity of this Metric Alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#severity MonitorMetricAlert#severity}
	Severity *float64 `field:"optional" json:"severity" yaml:"severity"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#tags MonitorMetricAlert#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// The location of the target resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#target_resource_location MonitorMetricAlert#target_resource_location}
	TargetResourceLocation *string `field:"optional" json:"targetResourceLocation" yaml:"targetResourceLocation"`
	// The resource type (e.g. `Microsoft.Compute/virtualMachines`) of the target resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#target_resource_type MonitorMetricAlert#target_resource_type}
	TargetResourceType *string `field:"optional" json:"targetResourceType" yaml:"targetResourceType"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#timeouts MonitorMetricAlert#timeouts}
	Timeouts *MonitorMetricAlertTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The period of time that is used to monitor alert activity, represented in ISO 8601 duration format.
	//
	// This value must be greater than `frequency`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_metric_alert#window_size MonitorMetricAlert#window_size}
	WindowSize *string `field:"optional" json:"windowSize" yaml:"windowSize"`
}

