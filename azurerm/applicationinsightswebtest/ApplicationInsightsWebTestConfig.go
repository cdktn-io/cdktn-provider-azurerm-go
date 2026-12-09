// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationinsightswebtest

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ApplicationInsightsWebTestConfig struct {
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
	// The ID of the Application Insights component on which the WebTest operates.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#application_insights_id ApplicationInsightsWebTest#application_insights_id}
	ApplicationInsightsId *string `field:"required" json:"applicationInsightsId" yaml:"applicationInsightsId"`
	// An XML configuration specification for a WebTest ([see here for more information](https://learn.microsoft.com/rest/api/application-insights/webtests/createorupdate/)).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#configuration ApplicationInsightsWebTest#configuration}
	Configuration *string `field:"required" json:"configuration" yaml:"configuration"`
	// A list of where to physically run the tests from to give global coverage for accessibility of your application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#geo_locations ApplicationInsightsWebTest#geo_locations}
	GeoLocations *[]*string `field:"required" json:"geoLocations" yaml:"geoLocations"`
	// The kind of web test that this web test watches. Choices are `ping` and `multistep`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#kind ApplicationInsightsWebTest#kind}
	Kind *string `field:"required" json:"kind" yaml:"kind"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#location ApplicationInsightsWebTest#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Application Insights WebTest.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#name ApplicationInsightsWebTest#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#resource_group_name ApplicationInsightsWebTest#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Purpose/user defined descriptive test for this WebTest.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#description ApplicationInsightsWebTest#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Whether the test is actively monitored.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#enabled ApplicationInsightsWebTest#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Interval in seconds between test runs for this WebTest.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#frequency ApplicationInsightsWebTest#frequency}
	Frequency *float64 `field:"optional" json:"frequency" yaml:"frequency"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#id ApplicationInsightsWebTest#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Allow for retries should this WebTest fail.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#retry_enabled ApplicationInsightsWebTest#retry_enabled}
	RetryEnabled interface{} `field:"optional" json:"retryEnabled" yaml:"retryEnabled"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#tags ApplicationInsightsWebTest#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// Seconds until this WebTest will timeout and fail.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#timeout ApplicationInsightsWebTest#timeout}
	Timeout *float64 `field:"optional" json:"timeout" yaml:"timeout"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_insights_web_test#timeouts ApplicationInsightsWebTest#timeouts}
	Timeouts *ApplicationInsightsWebTestTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

