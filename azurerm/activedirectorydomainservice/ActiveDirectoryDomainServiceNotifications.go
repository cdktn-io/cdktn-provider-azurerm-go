// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package activedirectorydomainservice


type ActiveDirectoryDomainServiceNotifications struct {
	// A list of additional email addresses to notify when there are alerts in the managed domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#additional_recipients ActiveDirectoryDomainService#additional_recipients}
	AdditionalRecipients *[]*string `field:"optional" json:"additionalRecipients" yaml:"additionalRecipients"`
	// Whether to notify members of the _AAD DC Administrators_ group when there are alerts in the managed domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#notify_dc_admins ActiveDirectoryDomainService#notify_dc_admins}
	NotifyDcAdmins interface{} `field:"optional" json:"notifyDcAdmins" yaml:"notifyDcAdmins"`
	// Whether to notify all Global Administrators when there are alerts in the managed domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service#notify_global_admins ActiveDirectoryDomainService#notify_global_admins}
	NotifyGlobalAdmins interface{} `field:"optional" json:"notifyGlobalAdmins" yaml:"notifyGlobalAdmins"`
}

