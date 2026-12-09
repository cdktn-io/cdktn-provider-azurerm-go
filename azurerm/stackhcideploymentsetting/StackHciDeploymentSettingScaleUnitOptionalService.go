// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcideploymentsetting


type StackHciDeploymentSettingScaleUnitOptionalService struct {
	// The name of custom location. A custom location will be created after the deployment is completed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#custom_location StackHciDeploymentSetting#custom_location}
	CustomLocation *string `field:"required" json:"customLocation" yaml:"customLocation"`
}

