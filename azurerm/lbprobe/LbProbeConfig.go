// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lbprobe

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type LbProbeConfig struct {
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
	// The ID of the LoadBalancer in which to create the Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_probe#loadbalancer_id LbProbe#loadbalancer_id}
	LoadbalancerId *string `field:"required" json:"loadbalancerId" yaml:"loadbalancerId"`
	// The name of the Probe.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_probe#name LbProbe#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Port on which the Probe queries the backend endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_probe#port LbProbe#port}
	Port *float64 `field:"required" json:"port" yaml:"port"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_probe#id LbProbe#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The interval, in seconds between probes to the backend endpoint for health status.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_probe#interval_in_seconds LbProbe#interval_in_seconds}
	IntervalInSeconds *float64 `field:"optional" json:"intervalInSeconds" yaml:"intervalInSeconds"`
	// How new connections are handled by the load balancer when all backend instances are probed down.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_probe#no_healthy_backends_behavior LbProbe#no_healthy_backends_behavior}
	NoHealthyBackendsBehavior *string `field:"optional" json:"noHealthyBackendsBehavior" yaml:"noHealthyBackendsBehavior"`
	// The number of failed probe attempts after which the backend endpoint is removed from rotation.
	//
	// NumberOfProbes multiplied by intervalInSeconds value must be greater or equal to 10. Endpoints are returned to rotation when at least one probe is successful.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_probe#number_of_probes LbProbe#number_of_probes}
	NumberOfProbes *float64 `field:"optional" json:"numberOfProbes" yaml:"numberOfProbes"`
	// The number of consecutive successful or failed probes that allow or deny traffic to this endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_probe#probe_threshold LbProbe#probe_threshold}
	ProbeThreshold *float64 `field:"optional" json:"probeThreshold" yaml:"probeThreshold"`
	// The protocol of the end point.
	//
	// If TCP is specified, a received ACK is required for the probe to be successful. If HTTP is specified, a 200 OK response from the specified URI is required for the probe to be successful.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_probe#protocol LbProbe#protocol}
	Protocol *string `field:"optional" json:"protocol" yaml:"protocol"`
	// The URI used for requesting health status from the backend endpoint. Otherwise, it is not allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_probe#request_path LbProbe#request_path}
	RequestPath *string `field:"optional" json:"requestPath" yaml:"requestPath"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_probe#timeouts LbProbe#timeouts}
	Timeouts *LbProbeTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

