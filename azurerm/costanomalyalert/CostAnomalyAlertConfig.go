// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package costanomalyalert

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type CostAnomalyAlertConfig struct {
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
	// The display name which should be used for this Cost Anomaly Alert.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_anomaly_alert#display_name CostAnomalyAlert#display_name}
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// A list of email addresses which the Anomaly Alerts are sent to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_anomaly_alert#email_addresses CostAnomalyAlert#email_addresses}
	EmailAddresses *[]*string `field:"required" json:"emailAddresses" yaml:"emailAddresses"`
	// The email subject of the Cost Anomaly Alerts. Maximum length of the subject is 50.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_anomaly_alert#email_subject CostAnomalyAlert#email_subject}
	EmailSubject *string `field:"required" json:"emailSubject" yaml:"emailSubject"`
	// The name which should be used for this Cost Anomaly Alert.
	//
	// The name can contain only lowercase letters, numbers and hyphens.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_anomaly_alert#name CostAnomalyAlert#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_anomaly_alert#id CostAnomalyAlert#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The message of the Cost Anomaly Alert. Maximum length of the message is 100.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_anomaly_alert#message CostAnomalyAlert#message}
	Message *string `field:"optional" json:"message" yaml:"message"`
	// The email address of the point of contact that should get the unsubscribe requests and notification emails.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_anomaly_alert#notification_email CostAnomalyAlert#notification_email}
	NotificationEmail *string `field:"optional" json:"notificationEmail" yaml:"notificationEmail"`
	// The ID of the Subscription this Cost Anomaly Alert is scoped to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_anomaly_alert#subscription_id CostAnomalyAlert#subscription_id}
	SubscriptionId *string `field:"optional" json:"subscriptionId" yaml:"subscriptionId"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cost_anomaly_alert#timeouts CostAnomalyAlert#timeouts}
	Timeouts *CostAnomalyAlertTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

