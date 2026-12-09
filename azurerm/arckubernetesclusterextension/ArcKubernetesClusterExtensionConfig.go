// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package arckubernetesclusterextension

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ArcKubernetesClusterExtensionConfig struct {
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
	// The Cluster ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#cluster_id ArcKubernetesClusterExtension#cluster_id}
	ClusterId *string `field:"required" json:"clusterId" yaml:"clusterId"`
	// The type of extension. For more information, refer to [Available Extensions for Arc-enabled Kubernetes clusters](https://learn.microsoft.com/azure/azure-arc/kubernetes/extensions-release).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#extension_type ArcKubernetesClusterExtension#extension_type}
	ExtensionType *string `field:"required" json:"extensionType" yaml:"extensionType"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#identity ArcKubernetesClusterExtension#identity}
	Identity *ArcKubernetesClusterExtensionIdentity `field:"required" json:"identity" yaml:"identity"`
	// The name which should be used for this Arc Kubernetes Cluster Extension.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#name ArcKubernetesClusterExtension#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Configuration settings that are sensitive, as name-value pairs for configuring this extension.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#configuration_protected_settings ArcKubernetesClusterExtension#configuration_protected_settings}
	ConfigurationProtectedSettings *map[string]*string `field:"optional" json:"configurationProtectedSettings" yaml:"configurationProtectedSettings"`
	// Configuration settings, as name-value pairs for configuring this extension.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#configuration_settings ArcKubernetesClusterExtension#configuration_settings}
	ConfigurationSettings *map[string]*string `field:"optional" json:"configurationSettings" yaml:"configurationSettings"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#id ArcKubernetesClusterExtension#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Namespace where the extension release must be placed for a cluster scoped extension.
	//
	// If this namespace does not exist, it will be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#release_namespace ArcKubernetesClusterExtension#release_namespace}
	ReleaseNamespace *string `field:"optional" json:"releaseNamespace" yaml:"releaseNamespace"`
	// The release train used by this extension.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#release_train ArcKubernetesClusterExtension#release_train}
	ReleaseTrain *string `field:"optional" json:"releaseTrain" yaml:"releaseTrain"`
	// Namespace where the extension will be created for a namespace scoped extension.
	//
	// If this namespace does not exist, it will be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#target_namespace ArcKubernetesClusterExtension#target_namespace}
	TargetNamespace *string `field:"optional" json:"targetNamespace" yaml:"targetNamespace"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#timeouts ArcKubernetesClusterExtension#timeouts}
	Timeouts *ArcKubernetesClusterExtensionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// User-specified version that the extension should pin to.
	//
	// If it is not set, Azure will use the latest version and auto upgrade it.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/arc_kubernetes_cluster_extension#version ArcKubernetesClusterExtension#version}
	Version *string `field:"optional" json:"version" yaml:"version"`
}

