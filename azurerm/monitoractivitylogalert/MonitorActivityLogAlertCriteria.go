// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitoractivitylogalert


type MonitorActivityLogAlertCriteria struct {
	// The category of the operation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#category MonitorActivityLogAlert#category}
	Category *string `field:"required" json:"category" yaml:"category"`
	// The email address or Azure Active Directory identifier of the user who performed the operation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#caller MonitorActivityLogAlert#caller}
	Caller *string `field:"optional" json:"caller" yaml:"caller"`
	// The severity level of the event.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#level MonitorActivityLogAlert#level}
	Level *string `field:"optional" json:"level" yaml:"level"`
	// A list of severity level of the event.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#levels MonitorActivityLogAlert#levels}
	Levels *[]*string `field:"optional" json:"levels" yaml:"levels"`
	// The Resource Manager Role-Based Access Control operation name. Supported operation should be of the form: `<resourceProvider>/<resourceType>/<operation>`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#operation_name MonitorActivityLogAlert#operation_name}
	OperationName *string `field:"optional" json:"operationName" yaml:"operationName"`
	// The recommendation category of the event.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#recommendation_category MonitorActivityLogAlert#recommendation_category}
	RecommendationCategory *string `field:"optional" json:"recommendationCategory" yaml:"recommendationCategory"`
	// The recommendation impact of the event.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#recommendation_impact MonitorActivityLogAlert#recommendation_impact}
	RecommendationImpact *string `field:"optional" json:"recommendationImpact" yaml:"recommendationImpact"`
	// The recommendation type of the event.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#recommendation_type MonitorActivityLogAlert#recommendation_type}
	RecommendationType *string `field:"optional" json:"recommendationType" yaml:"recommendationType"`
	// The name of Resource Group monitored by the activity log alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#resource_group MonitorActivityLogAlert#resource_group}
	ResourceGroup *string `field:"optional" json:"resourceGroup" yaml:"resourceGroup"`
	// A list of names of Resource Groups monitored by the activity log alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#resource_groups MonitorActivityLogAlert#resource_groups}
	ResourceGroups *[]*string `field:"optional" json:"resourceGroups" yaml:"resourceGroups"`
	// resource_health block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#resource_health MonitorActivityLogAlert#resource_health}
	ResourceHealth *MonitorActivityLogAlertCriteriaResourceHealth `field:"optional" json:"resourceHealth" yaml:"resourceHealth"`
	// The specific resource monitored by the activity log alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#resource_id MonitorActivityLogAlert#resource_id}
	ResourceId *string `field:"optional" json:"resourceId" yaml:"resourceId"`
	// A list of specific resources monitored by the activity log alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#resource_ids MonitorActivityLogAlert#resource_ids}
	ResourceIds *[]*string `field:"optional" json:"resourceIds" yaml:"resourceIds"`
	// The name of the Resource Provider monitored by the activity log alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#resource_provider MonitorActivityLogAlert#resource_provider}
	ResourceProvider *string `field:"optional" json:"resourceProvider" yaml:"resourceProvider"`
	// A list of names of Resource Providers monitored by the activity log alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#resource_providers MonitorActivityLogAlert#resource_providers}
	ResourceProviders *[]*string `field:"optional" json:"resourceProviders" yaml:"resourceProviders"`
	// The resource type monitored by the activity log alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#resource_type MonitorActivityLogAlert#resource_type}
	ResourceType *string `field:"optional" json:"resourceType" yaml:"resourceType"`
	// A list of resource types monitored by the activity log alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#resource_types MonitorActivityLogAlert#resource_types}
	ResourceTypes *[]*string `field:"optional" json:"resourceTypes" yaml:"resourceTypes"`
	// service_health block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#service_health MonitorActivityLogAlert#service_health}
	ServiceHealth *MonitorActivityLogAlertCriteriaServiceHealth `field:"optional" json:"serviceHealth" yaml:"serviceHealth"`
	// The status of the event. For example, `Started`, `Failed`, or `Succeeded`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#status MonitorActivityLogAlert#status}
	Status *string `field:"optional" json:"status" yaml:"status"`
	// A list of status of the event. For example, `Started`, `Failed`, or `Succeeded`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#statuses MonitorActivityLogAlert#statuses}
	Statuses *[]*string `field:"optional" json:"statuses" yaml:"statuses"`
	// The sub status of the event.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#sub_status MonitorActivityLogAlert#sub_status}
	SubStatus *string `field:"optional" json:"subStatus" yaml:"subStatus"`
	// A list of sub status of the event.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_activity_log_alert#sub_statuses MonitorActivityLogAlert#sub_statuses}
	SubStatuses *[]*string `field:"optional" json:"subStatuses" yaml:"subStatuses"`
}

