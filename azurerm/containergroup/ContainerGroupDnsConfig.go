// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containergroup


type ContainerGroupDnsConfig struct {
	// A list of nameservers the containers will search out to resolve requests.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#nameservers ContainerGroup#nameservers}
	Nameservers *[]*string `field:"required" json:"nameservers" yaml:"nameservers"`
	// A list of [resolver configuration options](https://man7.org/linux/man-pages/man5/resolv.conf.5.html).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#options ContainerGroup#options}
	Options *[]*string `field:"optional" json:"options" yaml:"options"`
	// A list of search domains that DNS requests will search along.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#search_domains ContainerGroup#search_domains}
	SearchDomains *[]*string `field:"optional" json:"searchDomains" yaml:"searchDomains"`
}

