// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package subnet

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/subnet/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet azurerm_subnet}.
type Subnet interface {
	cdktn.TerraformResource
	AddressPrefixes() *[]*string
	SetAddressPrefixes(val *[]*string)
	AddressPrefixesInput() *[]*string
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
	DefaultOutboundAccessEnabled() interface{}
	SetDefaultOutboundAccessEnabled(val interface{})
	DefaultOutboundAccessEnabledInput() interface{}
	Delegation() SubnetDelegationList
	DelegationInput() interface{}
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	// Experimental.
	ForEach() cdktn.ITerraformIterator
	// Experimental.
	SetForEach(val cdktn.ITerraformIterator)
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	Id() *string
	SetId(val *string)
	IdInput() *string
	IpAddressPool() SubnetIpAddressPoolOutputReference
	IpAddressPoolInput() *SubnetIpAddressPool
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	Name() *string
	SetName(val *string)
	NameInput() *string
	NetworkSecurityGroupId() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	NetworkSecurityGroupIdWo() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	SetNetworkSecurityGroupIdWo(val *string)
	NetworkSecurityGroupIdWoInput() *string
	NetworkSecurityGroupIdWoVersion() *float64
	SetNetworkSecurityGroupIdWoVersion(val *float64)
	NetworkSecurityGroupIdWoVersionInput() *float64
	// The tree node.
	Node() constructs.Node
	PrivateEndpointNetworkPolicies() *string
	SetPrivateEndpointNetworkPolicies(val *string)
	PrivateEndpointNetworkPoliciesInput() *string
	PrivateLinkServiceNetworkPoliciesEnabled() interface{}
	SetPrivateLinkServiceNetworkPoliciesEnabled(val interface{})
	PrivateLinkServiceNetworkPoliciesEnabledInput() interface{}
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
	ResourceGroupName() *string
	SetResourceGroupName(val *string)
	ResourceGroupNameInput() *string
	RouteTableId() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	RouteTableIdWo() *string
	// Deprecated: Write-only: the provider never returns this value; reading it always yields null by protocol contract. The getter remains for compatibility and will be removed in a future prebuilt-provider major.
	SetRouteTableIdWo(val *string)
	RouteTableIdWoInput() *string
	RouteTableIdWoVersion() *float64
	SetRouteTableIdWoVersion(val *float64)
	RouteTableIdWoVersionInput() *float64
	ServiceEndpoint() SubnetServiceEndpointList
	ServiceEndpointInput() interface{}
	ServiceEndpointPolicyIds() *[]*string
	SetServiceEndpointPolicyIds(val *[]*string)
	ServiceEndpointPolicyIdsInput() *[]*string
	SharingScope() *string
	SetSharingScope(val *string)
	SharingScopeInput() *string
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() SubnetTimeoutsOutputReference
	TimeoutsInput() interface{}
	VirtualNetworkName() *string
	SetVirtualNetworkName(val *string)
	VirtualNetworkNameInput() *string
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
	PutDelegation(value interface{})
	PutIpAddressPool(value *SubnetIpAddressPool)
	PutServiceEndpoint(value interface{})
	PutTimeouts(value *SubnetTimeouts)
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
	ResetAddressPrefixes()
	ResetDefaultOutboundAccessEnabled()
	ResetDelegation()
	ResetId()
	ResetIpAddressPool()
	ResetNetworkSecurityGroupIdWo()
	ResetNetworkSecurityGroupIdWoVersion()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetPrivateEndpointNetworkPolicies()
	ResetPrivateLinkServiceNetworkPoliciesEnabled()
	ResetRouteTableIdWo()
	ResetRouteTableIdWoVersion()
	ResetServiceEndpoint()
	ResetServiceEndpointPolicyIds()
	ResetSharingScope()
	ResetTimeouts()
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

// The jsii proxy struct for Subnet
type jsiiProxy_Subnet struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_Subnet) AddressPrefixes() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"addressPrefixes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) AddressPrefixesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"addressPrefixesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) DefaultOutboundAccessEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"defaultOutboundAccessEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) DefaultOutboundAccessEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"defaultOutboundAccessEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) Delegation() SubnetDelegationList {
	var returns SubnetDelegationList
	_jsii_.Get(
		j,
		"delegation",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) DelegationInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"delegationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) IpAddressPool() SubnetIpAddressPoolOutputReference {
	var returns SubnetIpAddressPoolOutputReference
	_jsii_.Get(
		j,
		"ipAddressPool",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) IpAddressPoolInput() *SubnetIpAddressPool {
	var returns *SubnetIpAddressPool
	_jsii_.Get(
		j,
		"ipAddressPoolInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) NameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) NetworkSecurityGroupId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"networkSecurityGroupId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) NetworkSecurityGroupIdWo() *string {
	var returns *string
	_jsii_.Get(
		j,
		"networkSecurityGroupIdWo",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) NetworkSecurityGroupIdWoInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"networkSecurityGroupIdWoInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) NetworkSecurityGroupIdWoVersion() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"networkSecurityGroupIdWoVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) NetworkSecurityGroupIdWoVersionInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"networkSecurityGroupIdWoVersionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) PrivateEndpointNetworkPolicies() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateEndpointNetworkPolicies",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) PrivateEndpointNetworkPoliciesInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateEndpointNetworkPoliciesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) PrivateLinkServiceNetworkPoliciesEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"privateLinkServiceNetworkPoliciesEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) PrivateLinkServiceNetworkPoliciesEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"privateLinkServiceNetworkPoliciesEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) ResourceGroupName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) ResourceGroupNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) RouteTableId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"routeTableId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) RouteTableIdWo() *string {
	var returns *string
	_jsii_.Get(
		j,
		"routeTableIdWo",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) RouteTableIdWoInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"routeTableIdWoInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) RouteTableIdWoVersion() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"routeTableIdWoVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) RouteTableIdWoVersionInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"routeTableIdWoVersionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) ServiceEndpoint() SubnetServiceEndpointList {
	var returns SubnetServiceEndpointList
	_jsii_.Get(
		j,
		"serviceEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) ServiceEndpointInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"serviceEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) ServiceEndpointPolicyIds() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"serviceEndpointPolicyIds",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) ServiceEndpointPolicyIdsInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"serviceEndpointPolicyIdsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) SharingScope() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sharingScope",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) SharingScopeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sharingScopeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) Timeouts() SubnetTimeoutsOutputReference {
	var returns SubnetTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) VirtualNetworkName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"virtualNetworkName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_Subnet) VirtualNetworkNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"virtualNetworkNameInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet azurerm_subnet} Resource.
func NewSubnet(scope constructs.Construct, id *string, config *SubnetConfig) Subnet {
	_init_.Initialize()

	if err := validateNewSubnetParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_Subnet{}

	_jsii_.Create(
		"@cdktn/provider-azurerm.subnet.Subnet",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/subnet azurerm_subnet} Resource.
func NewSubnet_Override(s Subnet, scope constructs.Construct, id *string, config *SubnetConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-azurerm.subnet.Subnet",
		[]interface{}{scope, id, config},
		s,
	)
}

func (j *jsiiProxy_Subnet)SetAddressPrefixes(val *[]*string) {
	if err := j.validateSetAddressPrefixesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"addressPrefixes",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetDefaultOutboundAccessEnabled(val interface{}) {
	if err := j.validateSetDefaultOutboundAccessEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"defaultOutboundAccessEnabled",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetNetworkSecurityGroupIdWo(val *string) {
	if err := j.validateSetNetworkSecurityGroupIdWoParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"networkSecurityGroupIdWo",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetNetworkSecurityGroupIdWoVersion(val *float64) {
	if err := j.validateSetNetworkSecurityGroupIdWoVersionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"networkSecurityGroupIdWoVersion",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetPrivateEndpointNetworkPolicies(val *string) {
	if err := j.validateSetPrivateEndpointNetworkPoliciesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"privateEndpointNetworkPolicies",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetPrivateLinkServiceNetworkPoliciesEnabled(val interface{}) {
	if err := j.validateSetPrivateLinkServiceNetworkPoliciesEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"privateLinkServiceNetworkPoliciesEnabled",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetResourceGroupName(val *string) {
	if err := j.validateSetResourceGroupNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"resourceGroupName",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetRouteTableIdWo(val *string) {
	if err := j.validateSetRouteTableIdWoParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"routeTableIdWo",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetRouteTableIdWoVersion(val *float64) {
	if err := j.validateSetRouteTableIdWoVersionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"routeTableIdWoVersion",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetServiceEndpointPolicyIds(val *[]*string) {
	if err := j.validateSetServiceEndpointPolicyIdsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"serviceEndpointPolicyIds",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetSharingScope(val *string) {
	if err := j.validateSetSharingScopeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sharingScope",
		val,
	)
}

func (j *jsiiProxy_Subnet)SetVirtualNetworkName(val *string) {
	if err := j.validateSetVirtualNetworkNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"virtualNetworkName",
		val,
	)
}

// Generates CDKTN code for importing a Subnet resource upon running "cdktn plan <stack-name>".
func Subnet_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateSubnet_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.subnet.Subnet",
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
func Subnet_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateSubnet_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.subnet.Subnet",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func Subnet_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateSubnet_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.subnet.Subnet",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func Subnet_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateSubnet_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.subnet.Subnet",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func Subnet_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-azurerm.subnet.Subnet",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (s *jsiiProxy_Subnet) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := s.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (s *jsiiProxy_Subnet) AddMoveTarget(moveTarget *string) {
	if err := s.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (s *jsiiProxy_Subnet) AddOverride(path *string, value interface{}) {
	if err := s.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (s *jsiiProxy_Subnet) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := s.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := s.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		s,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := s.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		s,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := s.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		s,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := s.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		s,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := s.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		s,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := s.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		s,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) GetStringAttribute(terraformAttribute *string) *string {
	if err := s.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		s,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := s.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		s,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := s.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (s *jsiiProxy_Subnet) InstanceFqn(key interface{}) *string {
	if err := s.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		s,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := s.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		s,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) MarkWriteOnlyAttribute(value interface{}) interface{} {
	if err := s.validateMarkWriteOnlyAttributeParameters(value); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		s,
		"markWriteOnlyAttribute",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) MoveFromId(id *string) {
	if err := s.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveFromId",
		[]interface{}{id},
	)
}

func (s *jsiiProxy_Subnet) MoveTo(moveTarget *string, index interface{}) {
	if err := s.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (s *jsiiProxy_Subnet) MoveToId(id *string) {
	if err := s.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveToId",
		[]interface{}{id},
	)
}

func (s *jsiiProxy_Subnet) OverrideLogicalId(newLogicalId *string) {
	if err := s.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (s *jsiiProxy_Subnet) PutDelegation(value interface{}) {
	if err := s.validatePutDelegationParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"putDelegation",
		[]interface{}{value},
	)
}

func (s *jsiiProxy_Subnet) PutIpAddressPool(value *SubnetIpAddressPool) {
	if err := s.validatePutIpAddressPoolParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"putIpAddressPool",
		[]interface{}{value},
	)
}

func (s *jsiiProxy_Subnet) PutServiceEndpoint(value interface{}) {
	if err := s.validatePutServiceEndpointParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"putServiceEndpoint",
		[]interface{}{value},
	)
}

func (s *jsiiProxy_Subnet) PutTimeouts(value *SubnetTimeouts) {
	if err := s.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (s *jsiiProxy_Subnet) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := s.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (s *jsiiProxy_Subnet) ResetAddressPrefixes() {
	_jsii_.InvokeVoid(
		s,
		"resetAddressPrefixes",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetDefaultOutboundAccessEnabled() {
	_jsii_.InvokeVoid(
		s,
		"resetDefaultOutboundAccessEnabled",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetDelegation() {
	_jsii_.InvokeVoid(
		s,
		"resetDelegation",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetId() {
	_jsii_.InvokeVoid(
		s,
		"resetId",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetIpAddressPool() {
	_jsii_.InvokeVoid(
		s,
		"resetIpAddressPool",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetNetworkSecurityGroupIdWo() {
	_jsii_.InvokeVoid(
		s,
		"resetNetworkSecurityGroupIdWo",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetNetworkSecurityGroupIdWoVersion() {
	_jsii_.InvokeVoid(
		s,
		"resetNetworkSecurityGroupIdWoVersion",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		s,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetPrivateEndpointNetworkPolicies() {
	_jsii_.InvokeVoid(
		s,
		"resetPrivateEndpointNetworkPolicies",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetPrivateLinkServiceNetworkPoliciesEnabled() {
	_jsii_.InvokeVoid(
		s,
		"resetPrivateLinkServiceNetworkPoliciesEnabled",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetRouteTableIdWo() {
	_jsii_.InvokeVoid(
		s,
		"resetRouteTableIdWo",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetRouteTableIdWoVersion() {
	_jsii_.InvokeVoid(
		s,
		"resetRouteTableIdWoVersion",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetServiceEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetServiceEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetServiceEndpointPolicyIds() {
	_jsii_.InvokeVoid(
		s,
		"resetServiceEndpointPolicyIds",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetSharingScope() {
	_jsii_.InvokeVoid(
		s,
		"resetSharingScope",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) ResetTimeouts() {
	_jsii_.InvokeVoid(
		s,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (s *jsiiProxy_Subnet) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		s,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_Subnet) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		s,
		"with",
		args,
		&returns,
	)

	return returns
}

