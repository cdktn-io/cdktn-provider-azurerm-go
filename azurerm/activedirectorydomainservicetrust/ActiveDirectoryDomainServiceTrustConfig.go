// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package activedirectorydomainservicetrust

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ActiveDirectoryDomainServiceTrustConfig struct {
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
	// The ID of the Active Directory Domain Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service_trust#domain_service_id ActiveDirectoryDomainServiceTrust#domain_service_id}
	DomainServiceId *string `field:"required" json:"domainServiceId" yaml:"domainServiceId"`
	// The name which should be used for this Active Directory Domain Service Trust.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service_trust#name ActiveDirectoryDomainServiceTrust#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The password of the inbound trust set in the on-premise Active Directory Domain Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service_trust#password ActiveDirectoryDomainServiceTrust#password}
	Password *string `field:"required" json:"password" yaml:"password"`
	// A list of DNS IPs that are used to resolve the on-premise Active Directory Domain Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service_trust#trusted_domain_dns_ips ActiveDirectoryDomainServiceTrust#trusted_domain_dns_ips}
	TrustedDomainDnsIps *[]*string `field:"required" json:"trustedDomainDnsIps" yaml:"trustedDomainDnsIps"`
	// The FQDN of the on-premise Active Directory Domain Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service_trust#trusted_domain_fqdn ActiveDirectoryDomainServiceTrust#trusted_domain_fqdn}
	TrustedDomainFqdn *string `field:"required" json:"trustedDomainFqdn" yaml:"trustedDomainFqdn"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service_trust#id ActiveDirectoryDomainServiceTrust#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/active_directory_domain_service_trust#timeouts ActiveDirectoryDomainServiceTrust#timeouts}
	Timeouts *ActiveDirectoryDomainServiceTrustTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

