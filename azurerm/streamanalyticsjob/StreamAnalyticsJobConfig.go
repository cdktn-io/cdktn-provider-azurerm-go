// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package streamanalyticsjob

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StreamAnalyticsJobConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#location StreamAnalyticsJob#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Stream Analytics Job.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#name StreamAnalyticsJob#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#resource_group_name StreamAnalyticsJob#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#transformation_query StreamAnalyticsJob#transformation_query}.
	TransformationQuery *string `field:"required" json:"transformationQuery" yaml:"transformationQuery"`
	// The compatibility level for this job - which controls certain runtime behaviours of the streaming job.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#compatibility_level StreamAnalyticsJob#compatibility_level}
	CompatibilityLevel *string `field:"optional" json:"compatibilityLevel" yaml:"compatibilityLevel"`
	// The policy for storing stream analytics content.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#content_storage_policy StreamAnalyticsJob#content_storage_policy}
	ContentStoragePolicy *string `field:"optional" json:"contentStoragePolicy" yaml:"contentStoragePolicy"`
	// The Data Locale of the Job, which [should be a supported .NET Culture](https://msdn.microsoft.com/library/system.globalization.culturetypes(v=vs.110).aspx).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#data_locale StreamAnalyticsJob#data_locale}
	DataLocale *string `field:"optional" json:"dataLocale" yaml:"dataLocale"`
	// The maximum tolerable delay in seconds where events arriving late could be included.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#events_late_arrival_max_delay_in_seconds StreamAnalyticsJob#events_late_arrival_max_delay_in_seconds}
	EventsLateArrivalMaxDelayInSeconds *float64 `field:"optional" json:"eventsLateArrivalMaxDelayInSeconds" yaml:"eventsLateArrivalMaxDelayInSeconds"`
	// The maximum tolerable delay in seconds where out-of-order events can be adjusted to be back in order.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#events_out_of_order_max_delay_in_seconds StreamAnalyticsJob#events_out_of_order_max_delay_in_seconds}
	EventsOutOfOrderMaxDelayInSeconds *float64 `field:"optional" json:"eventsOutOfOrderMaxDelayInSeconds" yaml:"eventsOutOfOrderMaxDelayInSeconds"`
	// The policy which should be applied to events which arrive out of order in the input event stream.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#events_out_of_order_policy StreamAnalyticsJob#events_out_of_order_policy}
	EventsOutOfOrderPolicy *string `field:"optional" json:"eventsOutOfOrderPolicy" yaml:"eventsOutOfOrderPolicy"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#id StreamAnalyticsJob#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#identity StreamAnalyticsJob#identity}
	Identity *StreamAnalyticsJobIdentity `field:"optional" json:"identity" yaml:"identity"`
	// job_storage_account block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#job_storage_account StreamAnalyticsJob#job_storage_account}
	JobStorageAccount *StreamAnalyticsJobJobStorageAccount `field:"optional" json:"jobStorageAccount" yaml:"jobStorageAccount"`
	// The policy which should be applied to events which arrive at the output and cannot be written to the external storage due to being malformed (such as missing column values, column values of wrong type or size).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#output_error_policy StreamAnalyticsJob#output_error_policy}
	OutputErrorPolicy *string `field:"optional" json:"outputErrorPolicy" yaml:"outputErrorPolicy"`
	// The SKU Name to use for the Stream Analytics Job.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#sku_name StreamAnalyticsJob#sku_name}
	SkuName *string `field:"optional" json:"skuName" yaml:"skuName"`
	// The ID of an existing Stream Analytics Cluster where the Stream Analytics Job should run.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#stream_analytics_cluster_id StreamAnalyticsJob#stream_analytics_cluster_id}
	StreamAnalyticsClusterId *string `field:"optional" json:"streamAnalyticsClusterId" yaml:"streamAnalyticsClusterId"`
	// The number of streaming units that the streaming job uses.
	//
	// A conversion table for V2 streaming units can be found [here](https://learn.microsoft.com/azure/stream-analytics/stream-analytics-streaming-unit-consumption#understand-streaming-unit-conversions-and-where-they-apply).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#streaming_units StreamAnalyticsJob#streaming_units}
	StreamingUnits *float64 `field:"optional" json:"streamingUnits" yaml:"streamingUnits"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#tags StreamAnalyticsJob#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#timeouts StreamAnalyticsJob#timeouts}
	Timeouts *StreamAnalyticsJobTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The type of the Stream Analytics Job.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stream_analytics_job#type StreamAnalyticsJob#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
}

