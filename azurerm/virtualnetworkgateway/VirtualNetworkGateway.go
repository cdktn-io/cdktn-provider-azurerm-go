// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package virtualnetworkgateway

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/virtualnetworkgateway/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway azurerm_virtual_network_gateway}.
type VirtualNetworkGateway interface {
	cdktn.TerraformResource
	ActiveActive() interface{}
	SetActiveActive(val interface{})
	ActiveActiveInput() interface{}
	BgpEnabled() interface{}
	SetBgpEnabled(val interface{})
	BgpEnabledInput() interface{}
	BgpRouteTranslationForNatEnabled() interface{}
	SetBgpRouteTranslationForNatEnabled(val interface{})
	BgpRouteTranslationForNatEnabledInput() interface{}
	BgpSettings() VirtualNetworkGatewayBgpSettingsOutputReference
	BgpSettingsInput() *VirtualNetworkGatewayBgpSettings
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	// Experimental.
	Connection() interface{}
	// Experimental.
	SetConnection(val interface{})
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	// Experimental.
	Count() interface{}
	// Experimental.
	SetCount(val interface{})
	CustomRoute() VirtualNetworkGatewayCustomRouteOutputReference
	CustomRouteInput() *VirtualNetworkGatewayCustomRoute
	DefaultLocalNetworkGatewayId() *string
	SetDefaultLocalNetworkGatewayId(val *string)
	DefaultLocalNetworkGatewayIdInput() *string
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	DnsForwardingEnabled() interface{}
	SetDnsForwardingEnabled(val interface{})
	DnsForwardingEnabledInput() interface{}
	EdgeZone() *string
	SetEdgeZone(val *string)
	EdgeZoneInput() *string
	// Experimental.
	ForEach() cdktn.ITerraformIterator
	// Experimental.
	SetForEach(val cdktn.ITerraformIterator)
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	Generation() *string
	SetGeneration(val *string)
	GenerationInput() *string
	Id() *string
	SetId(val *string)
	IdInput() *string
	IpConfiguration() VirtualNetworkGatewayIpConfigurationList
	IpConfigurationInput() interface{}
	IpSecReplayProtectionEnabled() interface{}
	SetIpSecReplayProtectionEnabled(val interface{})
	IpSecReplayProtectionEnabledInput() interface{}
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	Location() *string
	SetLocation(val *string)
	LocationInput() *string
	MaximumScaleUnit() *float64
	SetMaximumScaleUnit(val *float64)
	MaximumScaleUnitInput() *float64
	MinimumScaleUnit() *float64
	SetMinimumScaleUnit(val *float64)
	MinimumScaleUnitInput() *float64
	Name() *string
	SetName(val *string)
	NameInput() *string
	// The tree node.
	Node() constructs.Node
	PolicyGroup() VirtualNetworkGatewayPolicyGroupList
	PolicyGroupInput() interface{}
	PrivateIpAddressEnabled() interface{}
	SetPrivateIpAddressEnabled(val interface{})
	PrivateIpAddressEnabledInput() interface{}
	// Experimental.
	Provider() cdktn.TerraformProvider
	// Experimental.
	SetProvider(val cdktn.TerraformProvider)
	// Experimental.
	Provisioners() *[]interface{}
	// Experimental.
	SetProvisioners(val *[]interface{})
	// Experimental.
	RawOverrides() interface{}
	RemoteVnetTrafficEnabled() interface{}
	SetRemoteVnetTrafficEnabled(val interface{})
	RemoteVnetTrafficEnabledInput() interface{}
	ResourceGroupName() *string
	SetResourceGroupName(val *string)
	ResourceGroupNameInput() *string
	Sku() *string
	SetSku(val *string)
	SkuInput() *string
	Tags() *map[string]*string
	SetTags(val *map[string]*string)
	TagsInput() *map[string]*string
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() VirtualNetworkGatewayTimeoutsOutputReference
	TimeoutsInput() interface{}
	Type() *string
	SetType(val *string)
	TypeInput() *string
	VirtualWanTrafficEnabled() interface{}
	SetVirtualWanTrafficEnabled(val interface{})
	VirtualWanTrafficEnabledInput() interface{}
	VpnClientConfiguration() VirtualNetworkGatewayVpnClientConfigurationOutputReference
	VpnClientConfigurationInput() *VirtualNetworkGatewayVpnClientConfiguration
	VpnType() *string
	SetVpnType(val *string)
	VpnTypeInput() *string
	// Adds a dependency on another element, rendered in `depends_on` after the existing entries of `dependsOn`.
	// Experimental.
	AddDependsOn(dependency cdktn.ITerraformDependable)
	// Adds a user defined moveTarget string to this resource to be later used in .moveTo(moveTarget) to resolve the location of the move.
	// Experimental.
	AddMoveTarget(moveTarget *string)
	// Experimental.
	AddOverride(path *string, value interface{})
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	HasResourceMove() interface{}
	// Experimental.
	ImportFrom(id *string, provider cdktn.TerraformProvider)
	// Address of one instance of this resource when it was created with `forEach` or `count`, usable wherever an `fqn` is, e.g. to reach an attribute of that instance with `Fn.lookupNested(res.instanceFqn("key"), ["attr"])`, which renders `type.id["key"].attr`. `Fn.lookupNested(res.fqn, ["key", "attr"])` would render `type.id.key.attr`, which Terraform rejects for `for_each`.
	// Experimental.
	InstanceFqn(key interface{}) *string
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	// Wraps a write-only attribute's already-mapped value so that `ProviderFeature.WRITE_ONLY_ATTRIBUTES` usage is registered at *resolve* time instead of at mutation time (setter/constructor). Called by generated bindings from `synthesizeAttributes()` and `synthesizeHclAttributes()`, e.g. `secret_key_wo: this.markWriteOnlyAttribute(cdktn.stringToTerraform(this._secretKeyWo))`; not intended to be called directly.
	//
	// `undefined` passes through completely unchanged, so the existing
	// undefined-filtering that omits unset attributes from synthesized
	// output (see `resolve()` in `tokens/private/resolve.ts`, and the
	// `value.value !== undefined` filter in generated
	// `synthesizeHclAttributes()`) keeps working untouched. `null` is also
	// passed through unchanged: it already renders as an explicit
	// null-out and must not arm the validation either.
	//
	// Any other value - including one that will itself resolve to nothing
	// (e.g. a `Lazy`/`IResolvable` producer with no value to contribute) -
	// is wrapped in a token whose `resolve()` defers to the real resolver
	// first and registers usage only if what comes back is not
	// `null`/`undefined`; the resolved value is then returned unchanged,
	// so what actually renders is untouched by this wrapper. A producer
	// that resolves to `undefined` therefore neither registers usage nor
	// leaves anything behind in the synthesized attribute - the omission
	// behaves exactly as if the attribute had never been set.
	//
	// Registration goes through `_registerResolveDiscoveredProviderFeatureUsage`
	// rather than `registerProviderFeatureUsage`: usage here is only known at
	// resolve time, and a given element can be resolved across many
	// synthesis passes over its lifetime (repeated `app.synth()` calls,
	// tests reusing a construct tree), so it must represent only the CURRENT
	// pass rather than accumulate forever. Every validation-enabled entry
	// point (`App.synth`; `Testing.synth`/`synthHcl` with validations;
	// `StackSynthesizer.synthesize`) runs a prepare step that deactivates any
	// stale registration and then resolves every element's `toTerraform()`
	// before that same entry point's validations run - see
	// `TerraformStack._runPreparingResolve` - so whatever this closure
	// (re-)registers during that prepare step is always visible to the
	// validation that reads it afterwards, and nothing left over from an
	// earlier pass leaks into the current one.
	// Experimental.
	MarkWriteOnlyAttribute(value interface{}) interface{}
	// Move the resource corresponding to "id" to this resource.
	//
	// Note that the resource being moved from must be marked as moved using its instance function.
	// Experimental.
	MoveFromId(id *string)
	// Moves this resource to the target resource given by moveTarget.
	// Experimental.
	MoveTo(moveTarget *string, index interface{})
	// Moves this resource to the resource corresponding to "id".
	// Experimental.
	MoveToId(id *string)
	// Overrides the auto-generated logical ID with a specific ID.
	// Experimental.
	OverrideLogicalId(newLogicalId *string)
	PutBgpSettings(value *VirtualNetworkGatewayBgpSettings)
	PutCustomRoute(value *VirtualNetworkGatewayCustomRoute)
	PutIpConfiguration(value interface{})
	PutPolicyGroup(value interface{})
	PutTimeouts(value *VirtualNetworkGatewayTimeouts)
	PutVpnClientConfiguration(value *VirtualNetworkGatewayVpnClientConfiguration)
	// Registers a synth-time validation that the project's declared targetVersions admit the given provider-protocol feature family.
	//
	// Called by generated provider bindings when a versioned feature is
	// structurally in use - the element's existence in the construct tree
	// already implies the feature is used, e.g. constructing a
	// `TerraformEphemeralResource` at all - so, unlike
	// `_registerResolveDiscoveredProviderFeatureUsage`, this registration is
	// never deactivated by `_resetResolveDiscoveredProviderFeatureUsage`. Not
	// intended to be called directly by user code. Lives on `TerraformElement`
	// (rather than `TerraformResource`) so it covers any element subclass
	// that needs it.
	// Experimental.
	RegisterProviderFeatureUsage(feature cdktn.ProviderFeature)
	ResetActiveActive()
	ResetBgpEnabled()
	ResetBgpRouteTranslationForNatEnabled()
	ResetBgpSettings()
	ResetCustomRoute()
	ResetDefaultLocalNetworkGatewayId()
	ResetDnsForwardingEnabled()
	ResetEdgeZone()
	ResetGeneration()
	ResetId()
	ResetIpSecReplayProtectionEnabled()
	ResetMaximumScaleUnit()
	ResetMinimumScaleUnit()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetPolicyGroup()
	ResetPrivateIpAddressEnabled()
	ResetRemoteVnetTrafficEnabled()
	ResetTags()
	ResetTimeouts()
	ResetVirtualWanTrafficEnabled()
	ResetVpnClientConfiguration()
	ResetVpnType()
	SynthesizeAttributes() *map[string]interface{}
	SynthesizeHclAttributes() *map[string]interface{}
	// Experimental.
	ToHclTerraform() interface{}
	// Experimental.
	ToMetadata() interface{}
	// Returns a string representation of this construct.
	ToString() *string
	// Adds this resource to the terraform JSON output.
	// Experimental.
	ToTerraform() interface{}
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	//
	// Returns: This construct for chaining.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for VirtualNetworkGateway
type jsiiProxy_VirtualNetworkGateway struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_VirtualNetworkGateway) ActiveActive() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"activeActive",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) ActiveActiveInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"activeActiveInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) BgpEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"bgpEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) BgpEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"bgpEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) BgpRouteTranslationForNatEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"bgpRouteTranslationForNatEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) BgpRouteTranslationForNatEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"bgpRouteTranslationForNatEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) BgpSettings() VirtualNetworkGatewayBgpSettingsOutputReference {
	var returns VirtualNetworkGatewayBgpSettingsOutputReference
	_jsii_.Get(
		j,
		"bgpSettings",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) BgpSettingsInput() *VirtualNetworkGatewayBgpSettings {
	var returns *VirtualNetworkGatewayBgpSettings
	_jsii_.Get(
		j,
		"bgpSettingsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) CustomRoute() VirtualNetworkGatewayCustomRouteOutputReference {
	var returns VirtualNetworkGatewayCustomRouteOutputReference
	_jsii_.Get(
		j,
		"customRoute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) CustomRouteInput() *VirtualNetworkGatewayCustomRoute {
	var returns *VirtualNetworkGatewayCustomRoute
	_jsii_.Get(
		j,
		"customRouteInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) DefaultLocalNetworkGatewayId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultLocalNetworkGatewayId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) DefaultLocalNetworkGatewayIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultLocalNetworkGatewayIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) DnsForwardingEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"dnsForwardingEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) DnsForwardingEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"dnsForwardingEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) EdgeZone() *string {
	var returns *string
	_jsii_.Get(
		j,
		"edgeZone",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) EdgeZoneInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"edgeZoneInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Generation() *string {
	var returns *string
	_jsii_.Get(
		j,
		"generation",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) GenerationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"generationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) IpConfiguration() VirtualNetworkGatewayIpConfigurationList {
	var returns VirtualNetworkGatewayIpConfigurationList
	_jsii_.Get(
		j,
		"ipConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) IpConfigurationInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"ipConfigurationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) IpSecReplayProtectionEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"ipSecReplayProtectionEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) IpSecReplayProtectionEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"ipSecReplayProtectionEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) MaximumScaleUnit() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"maximumScaleUnit",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) MaximumScaleUnitInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"maximumScaleUnitInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) MinimumScaleUnit() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minimumScaleUnit",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) MinimumScaleUnitInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"minimumScaleUnitInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) NameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) PolicyGroup() VirtualNetworkGatewayPolicyGroupList {
	var returns VirtualNetworkGatewayPolicyGroupList
	_jsii_.Get(
		j,
		"policyGroup",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) PolicyGroupInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"policyGroupInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) PrivateIpAddressEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"privateIpAddressEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) PrivateIpAddressEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"privateIpAddressEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) RemoteVnetTrafficEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"remoteVnetTrafficEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) RemoteVnetTrafficEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"remoteVnetTrafficEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) ResourceGroupName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) ResourceGroupNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Sku() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sku",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) SkuInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"skuInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Tags() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) TagsInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"tagsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Timeouts() VirtualNetworkGatewayTimeoutsOutputReference {
	var returns VirtualNetworkGatewayTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) Type() *string {
	var returns *string
	_jsii_.Get(
		j,
		"type",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) TypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"typeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) VirtualWanTrafficEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"virtualWanTrafficEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) VirtualWanTrafficEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"virtualWanTrafficEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) VpnClientConfiguration() VirtualNetworkGatewayVpnClientConfigurationOutputReference {
	var returns VirtualNetworkGatewayVpnClientConfigurationOutputReference
	_jsii_.Get(
		j,
		"vpnClientConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) VpnClientConfigurationInput() *VirtualNetworkGatewayVpnClientConfiguration {
	var returns *VirtualNetworkGatewayVpnClientConfiguration
	_jsii_.Get(
		j,
		"vpnClientConfigurationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) VpnType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"vpnType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_VirtualNetworkGateway) VpnTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"vpnTypeInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway azurerm_virtual_network_gateway} Resource.
func NewVirtualNetworkGateway(scope constructs.Construct, id *string, config *VirtualNetworkGatewayConfig) VirtualNetworkGateway {
	_init_.Initialize()

	if err := validateNewVirtualNetworkGatewayParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_VirtualNetworkGateway{}

	_jsii_.Create(
		"@cdktn/provider-azurerm.virtualNetworkGateway.VirtualNetworkGateway",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/virtual_network_gateway azurerm_virtual_network_gateway} Resource.
func NewVirtualNetworkGateway_Override(v VirtualNetworkGateway, scope constructs.Construct, id *string, config *VirtualNetworkGatewayConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-azurerm.virtualNetworkGateway.VirtualNetworkGateway",
		[]interface{}{scope, id, config},
		v,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetActiveActive(val interface{}) {
	if err := j.validateSetActiveActiveParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"activeActive",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetBgpEnabled(val interface{}) {
	if err := j.validateSetBgpEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"bgpEnabled",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetBgpRouteTranslationForNatEnabled(val interface{}) {
	if err := j.validateSetBgpRouteTranslationForNatEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"bgpRouteTranslationForNatEnabled",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetDefaultLocalNetworkGatewayId(val *string) {
	if err := j.validateSetDefaultLocalNetworkGatewayIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"defaultLocalNetworkGatewayId",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetDnsForwardingEnabled(val interface{}) {
	if err := j.validateSetDnsForwardingEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"dnsForwardingEnabled",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetEdgeZone(val *string) {
	if err := j.validateSetEdgeZoneParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"edgeZone",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetGeneration(val *string) {
	if err := j.validateSetGenerationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"generation",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetIpSecReplayProtectionEnabled(val interface{}) {
	if err := j.validateSetIpSecReplayProtectionEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"ipSecReplayProtectionEnabled",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetMaximumScaleUnit(val *float64) {
	if err := j.validateSetMaximumScaleUnitParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"maximumScaleUnit",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetMinimumScaleUnit(val *float64) {
	if err := j.validateSetMinimumScaleUnitParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"minimumScaleUnit",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetPrivateIpAddressEnabled(val interface{}) {
	if err := j.validateSetPrivateIpAddressEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"privateIpAddressEnabled",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetRemoteVnetTrafficEnabled(val interface{}) {
	if err := j.validateSetRemoteVnetTrafficEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"remoteVnetTrafficEnabled",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetResourceGroupName(val *string) {
	if err := j.validateSetResourceGroupNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"resourceGroupName",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetSku(val *string) {
	if err := j.validateSetSkuParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sku",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetTags(val *map[string]*string) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetType(val *string) {
	if err := j.validateSetTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"type",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetVirtualWanTrafficEnabled(val interface{}) {
	if err := j.validateSetVirtualWanTrafficEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"virtualWanTrafficEnabled",
		val,
	)
}

func (j *jsiiProxy_VirtualNetworkGateway)SetVpnType(val *string) {
	if err := j.validateSetVpnTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"vpnType",
		val,
	)
}

// Generates CDKTN code for importing a VirtualNetworkGateway resource upon running "cdktn plan <stack-name>".
func VirtualNetworkGateway_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateVirtualNetworkGateway_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.virtualNetworkGateway.VirtualNetworkGateway",
		"generateConfigForImport",
		[]interface{}{scope, importToId, importFromId, provider},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func VirtualNetworkGateway_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateVirtualNetworkGateway_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.virtualNetworkGateway.VirtualNetworkGateway",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func VirtualNetworkGateway_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateVirtualNetworkGateway_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.virtualNetworkGateway.VirtualNetworkGateway",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func VirtualNetworkGateway_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateVirtualNetworkGateway_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.virtualNetworkGateway.VirtualNetworkGateway",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func VirtualNetworkGateway_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-azurerm.virtualNetworkGateway.VirtualNetworkGateway",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := v.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) AddMoveTarget(moveTarget *string) {
	if err := v.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) AddOverride(path *string, value interface{}) {
	if err := v.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := v.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		v,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := v.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		v,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := v.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		v,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := v.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		v,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := v.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		v,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := v.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		v,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := v.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		v,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) GetStringAttribute(terraformAttribute *string) *string {
	if err := v.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		v,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := v.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		v,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		v,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := v.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) InstanceFqn(key interface{}) *string {
	if err := v.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		v,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := v.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		v,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) MarkWriteOnlyAttribute(value interface{}) interface{} {
	if err := v.validateMarkWriteOnlyAttributeParameters(value); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		v,
		"markWriteOnlyAttribute",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) MoveFromId(id *string) {
	if err := v.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"moveFromId",
		[]interface{}{id},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) MoveTo(moveTarget *string, index interface{}) {
	if err := v.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) MoveToId(id *string) {
	if err := v.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"moveToId",
		[]interface{}{id},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) OverrideLogicalId(newLogicalId *string) {
	if err := v.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) PutBgpSettings(value *VirtualNetworkGatewayBgpSettings) {
	if err := v.validatePutBgpSettingsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putBgpSettings",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) PutCustomRoute(value *VirtualNetworkGatewayCustomRoute) {
	if err := v.validatePutCustomRouteParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putCustomRoute",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) PutIpConfiguration(value interface{}) {
	if err := v.validatePutIpConfigurationParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putIpConfiguration",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) PutPolicyGroup(value interface{}) {
	if err := v.validatePutPolicyGroupParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putPolicyGroup",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) PutTimeouts(value *VirtualNetworkGatewayTimeouts) {
	if err := v.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) PutVpnClientConfiguration(value *VirtualNetworkGatewayVpnClientConfiguration) {
	if err := v.validatePutVpnClientConfigurationParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"putVpnClientConfiguration",
		[]interface{}{value},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := v.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		v,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetActiveActive() {
	_jsii_.InvokeVoid(
		v,
		"resetActiveActive",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetBgpEnabled() {
	_jsii_.InvokeVoid(
		v,
		"resetBgpEnabled",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetBgpRouteTranslationForNatEnabled() {
	_jsii_.InvokeVoid(
		v,
		"resetBgpRouteTranslationForNatEnabled",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetBgpSettings() {
	_jsii_.InvokeVoid(
		v,
		"resetBgpSettings",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetCustomRoute() {
	_jsii_.InvokeVoid(
		v,
		"resetCustomRoute",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetDefaultLocalNetworkGatewayId() {
	_jsii_.InvokeVoid(
		v,
		"resetDefaultLocalNetworkGatewayId",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetDnsForwardingEnabled() {
	_jsii_.InvokeVoid(
		v,
		"resetDnsForwardingEnabled",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetEdgeZone() {
	_jsii_.InvokeVoid(
		v,
		"resetEdgeZone",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetGeneration() {
	_jsii_.InvokeVoid(
		v,
		"resetGeneration",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetId() {
	_jsii_.InvokeVoid(
		v,
		"resetId",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetIpSecReplayProtectionEnabled() {
	_jsii_.InvokeVoid(
		v,
		"resetIpSecReplayProtectionEnabled",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetMaximumScaleUnit() {
	_jsii_.InvokeVoid(
		v,
		"resetMaximumScaleUnit",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetMinimumScaleUnit() {
	_jsii_.InvokeVoid(
		v,
		"resetMinimumScaleUnit",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		v,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetPolicyGroup() {
	_jsii_.InvokeVoid(
		v,
		"resetPolicyGroup",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetPrivateIpAddressEnabled() {
	_jsii_.InvokeVoid(
		v,
		"resetPrivateIpAddressEnabled",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetRemoteVnetTrafficEnabled() {
	_jsii_.InvokeVoid(
		v,
		"resetRemoteVnetTrafficEnabled",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetTags() {
	_jsii_.InvokeVoid(
		v,
		"resetTags",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetTimeouts() {
	_jsii_.InvokeVoid(
		v,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetVirtualWanTrafficEnabled() {
	_jsii_.InvokeVoid(
		v,
		"resetVirtualWanTrafficEnabled",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetVpnClientConfiguration() {
	_jsii_.InvokeVoid(
		v,
		"resetVpnClientConfiguration",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) ResetVpnType() {
	_jsii_.InvokeVoid(
		v,
		"resetVpnType",
		nil, // no parameters
	)
}

func (v *jsiiProxy_VirtualNetworkGateway) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		v,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		v,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		v,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		v,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		v,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		v,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (v *jsiiProxy_VirtualNetworkGateway) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		v,
		"with",
		args,
		&returns,
	)

	return returns
}

