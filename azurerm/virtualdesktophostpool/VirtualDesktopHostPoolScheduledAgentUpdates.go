// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualdesktophostpool


type VirtualDesktopHostPoolScheduledAgentUpdates struct {
	// Enables or disables scheduled updates of the AVD agent components (RDAgent, Geneva Monitoring agent, and side-by-side stack) on session hosts.
	//
	// If this is enabled then up to two `schedule` blocks must be defined.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_host_pool#enabled VirtualDesktopHostPool#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// schedule block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_host_pool#schedule VirtualDesktopHostPool#schedule}
	Schedule interface{} `field:"optional" json:"schedule" yaml:"schedule"`
	// The time zone in which the agent update schedule will apply, [the possible values are defined here](https://jackstromberg.com/2017/01/list-of-time-zones-consumed-by-azure/). If `use_session_host_timezone` is enabled then it will override this setting.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_host_pool#timezone VirtualDesktopHostPool#timezone}
	Timezone *string `field:"optional" json:"timezone" yaml:"timezone"`
	// Whether scheduled agent updates should be applied based on the timezone of the affected session host.
	//
	// If configured then this setting overrides `timezone`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_desktop_host_pool#use_session_host_timezone VirtualDesktopHostPool#use_session_host_timezone}
	UseSessionHostTimezone interface{} `field:"optional" json:"useSessionHostTimezone" yaml:"useSessionHostTimezone"`
}

