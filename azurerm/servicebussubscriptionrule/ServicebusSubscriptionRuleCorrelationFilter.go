// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicebussubscriptionrule


type ServicebusSubscriptionRuleCorrelationFilter struct {
	// Content type of the message.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_subscription_rule#content_type ServicebusSubscriptionRule#content_type}
	ContentType *string `field:"optional" json:"contentType" yaml:"contentType"`
	// Identifier of the correlation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_subscription_rule#correlation_id ServicebusSubscriptionRule#correlation_id}
	CorrelationId *string `field:"optional" json:"correlationId" yaml:"correlationId"`
	// Application specific label.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_subscription_rule#label ServicebusSubscriptionRule#label}
	Label *string `field:"optional" json:"label" yaml:"label"`
	// Identifier of the message.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_subscription_rule#message_id ServicebusSubscriptionRule#message_id}
	MessageId *string `field:"optional" json:"messageId" yaml:"messageId"`
	// A list of user defined properties to be included in the filter. Specified as a map of name/value pairs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_subscription_rule#properties ServicebusSubscriptionRule#properties}
	Properties *map[string]*string `field:"optional" json:"properties" yaml:"properties"`
	// Address of the queue to reply to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_subscription_rule#reply_to ServicebusSubscriptionRule#reply_to}
	ReplyTo *string `field:"optional" json:"replyTo" yaml:"replyTo"`
	// Session identifier to reply to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_subscription_rule#reply_to_session_id ServicebusSubscriptionRule#reply_to_session_id}
	ReplyToSessionId *string `field:"optional" json:"replyToSessionId" yaml:"replyToSessionId"`
	// Session identifier.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_subscription_rule#session_id ServicebusSubscriptionRule#session_id}
	SessionId *string `field:"optional" json:"sessionId" yaml:"sessionId"`
	// Address to send to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_subscription_rule#to ServicebusSubscriptionRule#to}
	To *string `field:"optional" json:"to" yaml:"to"`
}

