// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kustoscript

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type KustoScriptConfig struct {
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
	// The ID of the Kusto Database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_script#database_id KustoScript#database_id}
	DatabaseId *string `field:"required" json:"databaseId" yaml:"databaseId"`
	// The name which should be used for this Kusto Script.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_script#name KustoScript#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Flag that indicates whether to continue if one of the command fails.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_script#continue_on_errors_enabled KustoScript#continue_on_errors_enabled}
	ContinueOnErrorsEnabled interface{} `field:"optional" json:"continueOnErrorsEnabled" yaml:"continueOnErrorsEnabled"`
	// A unique string. If changed the script will be applied again.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_script#force_an_update_when_value_changed KustoScript#force_an_update_when_value_changed}
	ForceAnUpdateWhenValueChanged *string `field:"optional" json:"forceAnUpdateWhenValueChanged" yaml:"forceAnUpdateWhenValueChanged"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_script#id KustoScript#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Whether the script caller's permissions remain in effect after the script has finished running.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_script#principal_permissions_action KustoScript#principal_permissions_action}
	PrincipalPermissionsAction *string `field:"optional" json:"principalPermissionsAction" yaml:"principalPermissionsAction"`
	// The SAS token used to access the script.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_script#sas_token KustoScript#sas_token}
	SasToken *string `field:"optional" json:"sasToken" yaml:"sasToken"`
	// The script content.
	//
	// This property should be used when the script is provided inline and not through file in an SA. Must not be used together with `url` and `sas_token` properties.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_script#script_content KustoScript#script_content}
	ScriptContent *string `field:"optional" json:"scriptContent" yaml:"scriptContent"`
	// The type of script commands.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_script#script_level KustoScript#script_level}
	ScriptLevel *string `field:"optional" json:"scriptLevel" yaml:"scriptLevel"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_script#timeouts KustoScript#timeouts}
	Timeouts *KustoScriptTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The URL to the KQL script blob file.
	//
	// Must not be used together with scriptContent property. Reference [this documentation](https://learn.microsoft.com/azure/data-explorer/database-script) that describes the commands that are allowed in the script.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kusto_script#url KustoScript#url}
	Url *string `field:"optional" json:"url" yaml:"url"`
}

