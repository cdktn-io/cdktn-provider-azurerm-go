// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterServiceMeshProfile struct {
	// The mode of the service mesh.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#mode KubernetesCluster#mode}
	Mode *string `field:"required" json:"mode" yaml:"mode"`
	// One to two Istio control plane revisions for managing minor upgrades using the canary upgrade process.
	//
	// For example, create the resource with `revisions` set to `["asm-1-27"]`. To start the canary upgrade, change `revisions` to `["asm-1-27", "asm-1-28"]`. To roll back the canary upgrade, revert to `["asm-1-27"]`. To confirm the upgrade, change to `["asm-1-28"]`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#revisions KubernetesCluster#revisions}
	Revisions *[]*string `field:"required" json:"revisions" yaml:"revisions"`
	// certificate_authority block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#certificate_authority KubernetesCluster#certificate_authority}
	CertificateAuthority *KubernetesClusterServiceMeshProfileCertificateAuthority `field:"optional" json:"certificateAuthority" yaml:"certificateAuthority"`
	// Whether Istio External Ingress Gateway is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#external_ingress_gateway_enabled KubernetesCluster#external_ingress_gateway_enabled}
	ExternalIngressGatewayEnabled interface{} `field:"optional" json:"externalIngressGatewayEnabled" yaml:"externalIngressGatewayEnabled"`
	// Whether Istio Internal Ingress Gateway is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#internal_ingress_gateway_enabled KubernetesCluster#internal_ingress_gateway_enabled}
	InternalIngressGatewayEnabled interface{} `field:"optional" json:"internalIngressGatewayEnabled" yaml:"internalIngressGatewayEnabled"`
}

