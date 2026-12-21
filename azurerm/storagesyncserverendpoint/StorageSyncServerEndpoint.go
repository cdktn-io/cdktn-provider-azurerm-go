// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storagesyncserverendpoint

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/storagesyncserverendpoint/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint azurerm_storage_sync_server_endpoint}.
type StorageSyncServerEndpoint interface {
	cdktn.TerraformResource
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	CloudTieringEnabled() interface{}
	SetCloudTieringEnabled(val interface{})
	CloudTieringEnabledInput() interface{}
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
	InitialDownloadPolicy() *string
	SetInitialDownloadPolicy(val *string)
	InitialDownloadPolicyInput() *string
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	LocalCacheMode() *string
	SetLocalCacheMode(val *string)
	LocalCacheModeInput() *string
	Name() *string
	SetName(val *string)
	NameInput() *string
	// The tree node.
	Node() constructs.Node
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
	RegisteredServerId() *string
	SetRegisteredServerId(val *string)
	RegisteredServerIdInput() *string
	ServerLocalPath() *string
	SetServerLocalPath(val *string)
	ServerLocalPathInput() *string
	StorageSyncGroupId() *string
	SetStorageSyncGroupId(val *string)
	StorageSyncGroupIdInput() *string
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	TierFilesOlderThanDays() *float64
	SetTierFilesOlderThanDays(val *float64)
	TierFilesOlderThanDaysInput() *float64
	Timeouts() StorageSyncServerEndpointTimeoutsOutputReference
	TimeoutsInput() interface{}
	VolumeFreeSpacePercent() *float64
	SetVolumeFreeSpacePercent(val *float64)
	VolumeFreeSpacePercentInput() *float64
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
	PutTimeouts(value *StorageSyncServerEndpointTimeouts)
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
	ResetCloudTieringEnabled()
	ResetId()
	ResetInitialDownloadPolicy()
	ResetLocalCacheMode()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetTierFilesOlderThanDays()
	ResetTimeouts()
	ResetVolumeFreeSpacePercent()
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

// The jsii proxy struct for StorageSyncServerEndpoint
type jsiiProxy_StorageSyncServerEndpoint struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_StorageSyncServerEndpoint) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) CloudTieringEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"cloudTieringEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) CloudTieringEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"cloudTieringEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) InitialDownloadPolicy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"initialDownloadPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) InitialDownloadPolicyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"initialDownloadPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) LocalCacheMode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"localCacheMode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) LocalCacheModeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"localCacheModeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) NameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) RegisteredServerId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"registeredServerId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) RegisteredServerIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"registeredServerIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) ServerLocalPath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serverLocalPath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) ServerLocalPathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serverLocalPathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) StorageSyncGroupId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"storageSyncGroupId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) StorageSyncGroupIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"storageSyncGroupIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) TierFilesOlderThanDays() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"tierFilesOlderThanDays",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) TierFilesOlderThanDaysInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"tierFilesOlderThanDaysInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) Timeouts() StorageSyncServerEndpointTimeoutsOutputReference {
	var returns StorageSyncServerEndpointTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) VolumeFreeSpacePercent() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"volumeFreeSpacePercent",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StorageSyncServerEndpoint) VolumeFreeSpacePercentInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"volumeFreeSpacePercentInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint azurerm_storage_sync_server_endpoint} Resource.
func NewStorageSyncServerEndpoint(scope constructs.Construct, id *string, config *StorageSyncServerEndpointConfig) StorageSyncServerEndpoint {
	_init_.Initialize()

	if err := validateNewStorageSyncServerEndpointParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_StorageSyncServerEndpoint{}

	_jsii_.Create(
		"@cdktn/provider-azurerm.storageSyncServerEndpoint.StorageSyncServerEndpoint",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_sync_server_endpoint azurerm_storage_sync_server_endpoint} Resource.
func NewStorageSyncServerEndpoint_Override(s StorageSyncServerEndpoint, scope constructs.Construct, id *string, config *StorageSyncServerEndpointConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-azurerm.storageSyncServerEndpoint.StorageSyncServerEndpoint",
		[]interface{}{scope, id, config},
		s,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetCloudTieringEnabled(val interface{}) {
	if err := j.validateSetCloudTieringEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"cloudTieringEnabled",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetInitialDownloadPolicy(val *string) {
	if err := j.validateSetInitialDownloadPolicyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"initialDownloadPolicy",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetLocalCacheMode(val *string) {
	if err := j.validateSetLocalCacheModeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"localCacheMode",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetRegisteredServerId(val *string) {
	if err := j.validateSetRegisteredServerIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"registeredServerId",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetServerLocalPath(val *string) {
	if err := j.validateSetServerLocalPathParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"serverLocalPath",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetStorageSyncGroupId(val *string) {
	if err := j.validateSetStorageSyncGroupIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"storageSyncGroupId",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetTierFilesOlderThanDays(val *float64) {
	if err := j.validateSetTierFilesOlderThanDaysParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tierFilesOlderThanDays",
		val,
	)
}

func (j *jsiiProxy_StorageSyncServerEndpoint)SetVolumeFreeSpacePercent(val *float64) {
	if err := j.validateSetVolumeFreeSpacePercentParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"volumeFreeSpacePercent",
		val,
	)
}

// Generates CDKTN code for importing a StorageSyncServerEndpoint resource upon running "cdktn plan <stack-name>".
func StorageSyncServerEndpoint_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateStorageSyncServerEndpoint_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.storageSyncServerEndpoint.StorageSyncServerEndpoint",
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
func StorageSyncServerEndpoint_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateStorageSyncServerEndpoint_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.storageSyncServerEndpoint.StorageSyncServerEndpoint",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func StorageSyncServerEndpoint_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateStorageSyncServerEndpoint_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.storageSyncServerEndpoint.StorageSyncServerEndpoint",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func StorageSyncServerEndpoint_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateStorageSyncServerEndpoint_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.storageSyncServerEndpoint.StorageSyncServerEndpoint",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func StorageSyncServerEndpoint_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-azurerm.storageSyncServerEndpoint.StorageSyncServerEndpoint",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (s *jsiiProxy_StorageSyncServerEndpoint) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := s.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) AddMoveTarget(moveTarget *string) {
	if err := s.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) AddOverride(path *string, value interface{}) {
	if err := s.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) GetStringAttribute(terraformAttribute *string) *string {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := s.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) InstanceFqn(key interface{}) *string {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) MarkWriteOnlyAttribute(value interface{}) interface{} {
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

func (s *jsiiProxy_StorageSyncServerEndpoint) MoveFromId(id *string) {
	if err := s.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveFromId",
		[]interface{}{id},
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) MoveTo(moveTarget *string, index interface{}) {
	if err := s.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) MoveToId(id *string) {
	if err := s.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"moveToId",
		[]interface{}{id},
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) OverrideLogicalId(newLogicalId *string) {
	if err := s.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) PutTimeouts(value *StorageSyncServerEndpointTimeouts) {
	if err := s.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := s.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ResetCloudTieringEnabled() {
	_jsii_.InvokeVoid(
		s,
		"resetCloudTieringEnabled",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ResetId() {
	_jsii_.InvokeVoid(
		s,
		"resetId",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ResetInitialDownloadPolicy() {
	_jsii_.InvokeVoid(
		s,
		"resetInitialDownloadPolicy",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ResetLocalCacheMode() {
	_jsii_.InvokeVoid(
		s,
		"resetLocalCacheMode",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		s,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ResetTierFilesOlderThanDays() {
	_jsii_.InvokeVoid(
		s,
		"resetTierFilesOlderThanDays",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ResetTimeouts() {
	_jsii_.InvokeVoid(
		s,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ResetVolumeFreeSpacePercent() {
	_jsii_.InvokeVoid(
		s,
		"resetVolumeFreeSpacePercent",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StorageSyncServerEndpoint) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StorageSyncServerEndpoint) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		s,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StorageSyncServerEndpoint) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StorageSyncServerEndpoint) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

