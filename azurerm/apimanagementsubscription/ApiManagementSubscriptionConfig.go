// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package apimanagementsubscription

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ApiManagementSubscriptionConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#api_management_name ApiManagementSubscription#api_management_name}.
	ApiManagementName *string `field:"required" json:"apiManagementName" yaml:"apiManagementName"`
	// The display name of this Subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#display_name ApiManagementSubscription#display_name}
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#resource_group_name ApiManagementSubscription#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Whether tracing can be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#allow_tracing ApiManagementSubscription#allow_tracing}
	AllowTracing interface{} `field:"optional" json:"allowTracing" yaml:"allowTracing"`
	// The ID of the API which should be assigned to this Subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#api_id ApiManagementSubscription#api_id}
	ApiId *string `field:"optional" json:"apiId" yaml:"apiId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#id ApiManagementSubscription#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The primary subscription key to use for the subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#primary_key ApiManagementSubscription#primary_key}
	PrimaryKey *string `field:"optional" json:"primaryKey" yaml:"primaryKey"`
	// The ID of the Product which should be assigned to this Subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#product_id ApiManagementSubscription#product_id}
	ProductId *string `field:"optional" json:"productId" yaml:"productId"`
	// The secondary subscription key to use for the subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#secondary_key ApiManagementSubscription#secondary_key}
	SecondaryKey *string `field:"optional" json:"secondaryKey" yaml:"secondaryKey"`
	// The state of this Subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#state ApiManagementSubscription#state}
	State *string `field:"optional" json:"state" yaml:"state"`
	// An Identifier which should used as the ID of this Subscription.
	//
	// If not specified a new Subscription ID will be generated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#subscription_id ApiManagementSubscription#subscription_id}
	SubscriptionId *string `field:"optional" json:"subscriptionId" yaml:"subscriptionId"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#timeouts ApiManagementSubscription#timeouts}
	Timeouts *ApiManagementSubscriptionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The ID of the User which should be assigned to this Subscription.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/api_management_subscription#user_id ApiManagementSubscription#user_id}
	UserId *string `field:"optional" json:"userId" yaml:"userId"`
}

