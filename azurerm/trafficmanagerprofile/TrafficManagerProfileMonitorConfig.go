// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package trafficmanagerprofile


type TrafficManagerProfileMonitorConfig struct {
	// The port number used by the monitoring checks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_profile#port TrafficManagerProfile#port}
	Port *float64 `field:"required" json:"port" yaml:"port"`
	// The protocol used by the monitoring checks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_profile#protocol TrafficManagerProfile#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// custom_header block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_profile#custom_header TrafficManagerProfile#custom_header}
	CustomHeader interface{} `field:"optional" json:"customHeader" yaml:"customHeader"`
	// A list of status code ranges in the format of `100-101`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_profile#expected_status_code_ranges TrafficManagerProfile#expected_status_code_ranges}
	ExpectedStatusCodeRanges *[]*string `field:"optional" json:"expectedStatusCodeRanges" yaml:"expectedStatusCodeRanges"`
	// The interval used to check the endpoint health from a Traffic Manager probing agent.
	//
	// You can specify two values here: `30` (normal probing) and `10` (fast probing).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_profile#interval_in_seconds TrafficManagerProfile#interval_in_seconds}
	IntervalInSeconds *float64 `field:"optional" json:"intervalInSeconds" yaml:"intervalInSeconds"`
	// The path used by the monitoring checks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_profile#path TrafficManagerProfile#path}
	Path *string `field:"optional" json:"path" yaml:"path"`
	// The amount of time the Traffic Manager probing agent should wait before considering that check a failure when a health check probe is sent to the endpoint.
	//
	// If `interval_in_seconds` is set to `30`, then `timeout_in_seconds` can be between `5` and `10`. If `interval_in_seconds` is set to `10`, then valid values are between `5` and `9` and `timeout_in_seconds` is required.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_profile#timeout_in_seconds TrafficManagerProfile#timeout_in_seconds}
	TimeoutInSeconds *float64 `field:"optional" json:"timeoutInSeconds" yaml:"timeoutInSeconds"`
	// The number of failures a Traffic Manager probing agent tolerates before marking that endpoint as unhealthy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/traffic_manager_profile#tolerated_number_of_failures TrafficManagerProfile#tolerated_number_of_failures}
	ToleratedNumberOfFailures *float64 `field:"optional" json:"toleratedNumberOfFailures" yaml:"toleratedNumberOfFailures"`
}

