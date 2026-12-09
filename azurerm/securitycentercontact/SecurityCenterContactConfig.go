// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securitycentercontact

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SecurityCenterContactConfig struct {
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
	// Whether to send security alerts notifications to the security contact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_contact#alert_notifications SecurityCenterContact#alert_notifications}
	AlertNotifications interface{} `field:"required" json:"alertNotifications" yaml:"alertNotifications"`
	// Whether to send security alerts notifications to subscription admins.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_contact#alerts_to_admins SecurityCenterContact#alerts_to_admins}
	AlertsToAdmins interface{} `field:"required" json:"alertsToAdmins" yaml:"alertsToAdmins"`
	// The email of the Security Center Contact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_contact#email SecurityCenterContact#email}
	Email *string `field:"required" json:"email" yaml:"email"`
	// The name of the Security Center Contact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_contact#name SecurityCenterContact#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_contact#id SecurityCenterContact#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The phone number of the Security Center Contact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_contact#phone SecurityCenterContact#phone}
	Phone *string `field:"optional" json:"phone" yaml:"phone"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_contact#timeouts SecurityCenterContact#timeouts}
	Timeouts *SecurityCenterContactTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

