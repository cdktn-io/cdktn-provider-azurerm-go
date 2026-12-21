// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/batchpool/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool azurerm_batch_pool}.
type BatchPool interface {
	cdktn.TerraformResource
	AccountName() *string
	SetAccountName(val *string)
	AccountNameInput() *string
	AutoScale() BatchPoolAutoScaleOutputReference
	AutoScaleInput() *BatchPoolAutoScale
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	// Experimental.
	Connection() interface{}
	// Experimental.
	SetConnection(val interface{})
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	ContainerConfiguration() BatchPoolContainerConfigurationOutputReference
	ContainerConfigurationInput() *BatchPoolContainerConfiguration
	// Experimental.
	Count() interface{}
	// Experimental.
	SetCount(val interface{})
	DataDisks() BatchPoolDataDisksList
	DataDisksInput() interface{}
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	DiskEncryption() BatchPoolDiskEncryptionList
	DiskEncryptionInput() interface{}
	DisplayName() *string
	SetDisplayName(val *string)
	DisplayNameInput() *string
	Extensions() BatchPoolExtensionsList
	ExtensionsInput() interface{}
	FixedScale() BatchPoolFixedScaleOutputReference
	FixedScaleInput() *BatchPoolFixedScale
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
	Identity() BatchPoolIdentityOutputReference
	IdentityInput() *BatchPoolIdentity
	IdInput() *string
	InterNodeCommunication() *string
	SetInterNodeCommunication(val *string)
	InterNodeCommunicationInput() *string
	LicenseType() *string
	SetLicenseType(val *string)
	LicenseTypeInput() *string
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	MaxTasksPerNode() *float64
	SetMaxTasksPerNode(val *float64)
	MaxTasksPerNodeInput() *float64
	Metadata() *map[string]*string
	SetMetadata(val *map[string]*string)
	MetadataInput() *map[string]*string
	Mount() BatchPoolMountList
	MountInput() interface{}
	Name() *string
	SetName(val *string)
	NameInput() *string
	NetworkConfiguration() BatchPoolNetworkConfigurationOutputReference
	NetworkConfigurationInput() *BatchPoolNetworkConfiguration
	// The tree node.
	Node() constructs.Node
	NodeAgentSkuId() *string
	SetNodeAgentSkuId(val *string)
	NodeAgentSkuIdInput() *string
	NodePlacement() BatchPoolNodePlacementList
	NodePlacementInput() interface{}
	OsDiskPlacement() *string
	SetOsDiskPlacement(val *string)
	OsDiskPlacementInput() *string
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
	SecurityProfile() BatchPoolSecurityProfileOutputReference
	SecurityProfileInput() *BatchPoolSecurityProfile
	StartTask() BatchPoolStartTaskOutputReference
	StartTaskInput() *BatchPoolStartTask
	StopPendingResizeOperation() interface{}
	SetStopPendingResizeOperation(val interface{})
	StopPendingResizeOperationInput() interface{}
	StorageImageReference() BatchPoolStorageImageReferenceOutputReference
	StorageImageReferenceInput() *BatchPoolStorageImageReference
	TargetNodeCommunicationMode() *string
	SetTargetNodeCommunicationMode(val *string)
	TargetNodeCommunicationModeInput() *string
	TaskSchedulingPolicy() BatchPoolTaskSchedulingPolicyList
	TaskSchedulingPolicyInput() interface{}
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() BatchPoolTimeoutsOutputReference
	TimeoutsInput() interface{}
	UserAccounts() BatchPoolUserAccountsList
	UserAccountsInput() interface{}
	VmSize() *string
	SetVmSize(val *string)
	VmSizeInput() *string
	Windows() BatchPoolWindowsList
	WindowsInput() interface{}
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
	PutAutoScale(value *BatchPoolAutoScale)
	PutContainerConfiguration(value *BatchPoolContainerConfiguration)
	PutDataDisks(value interface{})
	PutDiskEncryption(value interface{})
	PutExtensions(value interface{})
	PutFixedScale(value *BatchPoolFixedScale)
	PutIdentity(value *BatchPoolIdentity)
	PutMount(value interface{})
	PutNetworkConfiguration(value *BatchPoolNetworkConfiguration)
	PutNodePlacement(value interface{})
	PutSecurityProfile(value *BatchPoolSecurityProfile)
	PutStartTask(value *BatchPoolStartTask)
	PutStorageImageReference(value *BatchPoolStorageImageReference)
	PutTaskSchedulingPolicy(value interface{})
	PutTimeouts(value *BatchPoolTimeouts)
	PutUserAccounts(value interface{})
	PutWindows(value interface{})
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
	ResetAutoScale()
	ResetContainerConfiguration()
	ResetDataDisks()
	ResetDiskEncryption()
	ResetDisplayName()
	ResetExtensions()
	ResetFixedScale()
	ResetId()
	ResetIdentity()
	ResetInterNodeCommunication()
	ResetLicenseType()
	ResetMaxTasksPerNode()
	ResetMetadata()
	ResetMount()
	ResetNetworkConfiguration()
	ResetNodePlacement()
	ResetOsDiskPlacement()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetSecurityProfile()
	ResetStartTask()
	ResetStopPendingResizeOperation()
	ResetTargetNodeCommunicationMode()
	ResetTaskSchedulingPolicy()
	ResetTimeouts()
	ResetUserAccounts()
	ResetWindows()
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

// The jsii proxy struct for BatchPool
type jsiiProxy_BatchPool struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_BatchPool) AccountName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accountName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) AccountNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accountNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) AutoScale() BatchPoolAutoScaleOutputReference {
	var returns BatchPoolAutoScaleOutputReference
	_jsii_.Get(
		j,
		"autoScale",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) AutoScaleInput() *BatchPoolAutoScale {
	var returns *BatchPoolAutoScale
	_jsii_.Get(
		j,
		"autoScaleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) ContainerConfiguration() BatchPoolContainerConfigurationOutputReference {
	var returns BatchPoolContainerConfigurationOutputReference
	_jsii_.Get(
		j,
		"containerConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) ContainerConfigurationInput() *BatchPoolContainerConfiguration {
	var returns *BatchPoolContainerConfiguration
	_jsii_.Get(
		j,
		"containerConfigurationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) DataDisks() BatchPoolDataDisksList {
	var returns BatchPoolDataDisksList
	_jsii_.Get(
		j,
		"dataDisks",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) DataDisksInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"dataDisksInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) DiskEncryption() BatchPoolDiskEncryptionList {
	var returns BatchPoolDiskEncryptionList
	_jsii_.Get(
		j,
		"diskEncryption",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) DiskEncryptionInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"diskEncryptionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) DisplayName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) DisplayNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Extensions() BatchPoolExtensionsList {
	var returns BatchPoolExtensionsList
	_jsii_.Get(
		j,
		"extensions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) ExtensionsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"extensionsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) FixedScale() BatchPoolFixedScaleOutputReference {
	var returns BatchPoolFixedScaleOutputReference
	_jsii_.Get(
		j,
		"fixedScale",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) FixedScaleInput() *BatchPoolFixedScale {
	var returns *BatchPoolFixedScale
	_jsii_.Get(
		j,
		"fixedScaleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Identity() BatchPoolIdentityOutputReference {
	var returns BatchPoolIdentityOutputReference
	_jsii_.Get(
		j,
		"identity",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) IdentityInput() *BatchPoolIdentity {
	var returns *BatchPoolIdentity
	_jsii_.Get(
		j,
		"identityInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) InterNodeCommunication() *string {
	var returns *string
	_jsii_.Get(
		j,
		"interNodeCommunication",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) InterNodeCommunicationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"interNodeCommunicationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) LicenseType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"licenseType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) LicenseTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"licenseTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) MaxTasksPerNode() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"maxTasksPerNode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) MaxTasksPerNodeInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"maxTasksPerNodeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Metadata() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"metadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) MetadataInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"metadataInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Mount() BatchPoolMountList {
	var returns BatchPoolMountList
	_jsii_.Get(
		j,
		"mount",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) MountInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"mountInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) NameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) NetworkConfiguration() BatchPoolNetworkConfigurationOutputReference {
	var returns BatchPoolNetworkConfigurationOutputReference
	_jsii_.Get(
		j,
		"networkConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) NetworkConfigurationInput() *BatchPoolNetworkConfiguration {
	var returns *BatchPoolNetworkConfiguration
	_jsii_.Get(
		j,
		"networkConfigurationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) NodeAgentSkuId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nodeAgentSkuId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) NodeAgentSkuIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nodeAgentSkuIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) NodePlacement() BatchPoolNodePlacementList {
	var returns BatchPoolNodePlacementList
	_jsii_.Get(
		j,
		"nodePlacement",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) NodePlacementInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"nodePlacementInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) OsDiskPlacement() *string {
	var returns *string
	_jsii_.Get(
		j,
		"osDiskPlacement",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) OsDiskPlacementInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"osDiskPlacementInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) ResourceGroupName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) ResourceGroupNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) SecurityProfile() BatchPoolSecurityProfileOutputReference {
	var returns BatchPoolSecurityProfileOutputReference
	_jsii_.Get(
		j,
		"securityProfile",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) SecurityProfileInput() *BatchPoolSecurityProfile {
	var returns *BatchPoolSecurityProfile
	_jsii_.Get(
		j,
		"securityProfileInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) StartTask() BatchPoolStartTaskOutputReference {
	var returns BatchPoolStartTaskOutputReference
	_jsii_.Get(
		j,
		"startTask",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) StartTaskInput() *BatchPoolStartTask {
	var returns *BatchPoolStartTask
	_jsii_.Get(
		j,
		"startTaskInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) StopPendingResizeOperation() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"stopPendingResizeOperation",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) StopPendingResizeOperationInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"stopPendingResizeOperationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) StorageImageReference() BatchPoolStorageImageReferenceOutputReference {
	var returns BatchPoolStorageImageReferenceOutputReference
	_jsii_.Get(
		j,
		"storageImageReference",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) StorageImageReferenceInput() *BatchPoolStorageImageReference {
	var returns *BatchPoolStorageImageReference
	_jsii_.Get(
		j,
		"storageImageReferenceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) TargetNodeCommunicationMode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"targetNodeCommunicationMode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) TargetNodeCommunicationModeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"targetNodeCommunicationModeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) TaskSchedulingPolicy() BatchPoolTaskSchedulingPolicyList {
	var returns BatchPoolTaskSchedulingPolicyList
	_jsii_.Get(
		j,
		"taskSchedulingPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) TaskSchedulingPolicyInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"taskSchedulingPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Timeouts() BatchPoolTimeoutsOutputReference {
	var returns BatchPoolTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) UserAccounts() BatchPoolUserAccountsList {
	var returns BatchPoolUserAccountsList
	_jsii_.Get(
		j,
		"userAccounts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) UserAccountsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"userAccountsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) VmSize() *string {
	var returns *string
	_jsii_.Get(
		j,
		"vmSize",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) VmSizeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"vmSizeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) Windows() BatchPoolWindowsList {
	var returns BatchPoolWindowsList
	_jsii_.Get(
		j,
		"windows",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_BatchPool) WindowsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"windowsInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool azurerm_batch_pool} Resource.
func NewBatchPool(scope constructs.Construct, id *string, config *BatchPoolConfig) BatchPool {
	_init_.Initialize()

	if err := validateNewBatchPoolParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_BatchPool{}

	_jsii_.Create(
		"@cdktn/provider-azurerm.batchPool.BatchPool",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool azurerm_batch_pool} Resource.
func NewBatchPool_Override(b BatchPool, scope constructs.Construct, id *string, config *BatchPoolConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-azurerm.batchPool.BatchPool",
		[]interface{}{scope, id, config},
		b,
	)
}

func (j *jsiiProxy_BatchPool)SetAccountName(val *string) {
	if err := j.validateSetAccountNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"accountName",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetDisplayName(val *string) {
	if err := j.validateSetDisplayNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"displayName",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetInterNodeCommunication(val *string) {
	if err := j.validateSetInterNodeCommunicationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"interNodeCommunication",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetLicenseType(val *string) {
	if err := j.validateSetLicenseTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"licenseType",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetMaxTasksPerNode(val *float64) {
	if err := j.validateSetMaxTasksPerNodeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"maxTasksPerNode",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetMetadata(val *map[string]*string) {
	if err := j.validateSetMetadataParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"metadata",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetNodeAgentSkuId(val *string) {
	if err := j.validateSetNodeAgentSkuIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"nodeAgentSkuId",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetOsDiskPlacement(val *string) {
	if err := j.validateSetOsDiskPlacementParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"osDiskPlacement",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetResourceGroupName(val *string) {
	if err := j.validateSetResourceGroupNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"resourceGroupName",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetStopPendingResizeOperation(val interface{}) {
	if err := j.validateSetStopPendingResizeOperationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"stopPendingResizeOperation",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetTargetNodeCommunicationMode(val *string) {
	if err := j.validateSetTargetNodeCommunicationModeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"targetNodeCommunicationMode",
		val,
	)
}

func (j *jsiiProxy_BatchPool)SetVmSize(val *string) {
	if err := j.validateSetVmSizeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"vmSize",
		val,
	)
}

// Generates CDKTN code for importing a BatchPool resource upon running "cdktn plan <stack-name>".
func BatchPool_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateBatchPool_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.batchPool.BatchPool",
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
func BatchPool_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateBatchPool_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.batchPool.BatchPool",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func BatchPool_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateBatchPool_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.batchPool.BatchPool",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func BatchPool_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateBatchPool_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.batchPool.BatchPool",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func BatchPool_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-azurerm.batchPool.BatchPool",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (b *jsiiProxy_BatchPool) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := b.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (b *jsiiProxy_BatchPool) AddMoveTarget(moveTarget *string) {
	if err := b.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (b *jsiiProxy_BatchPool) AddOverride(path *string, value interface{}) {
	if err := b.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (b *jsiiProxy_BatchPool) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := b.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		b,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := b.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		b,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := b.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		b,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := b.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		b,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := b.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		b,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := b.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		b,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := b.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		b,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) GetStringAttribute(terraformAttribute *string) *string {
	if err := b.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		b,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := b.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		b,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		b,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := b.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (b *jsiiProxy_BatchPool) InstanceFqn(key interface{}) *string {
	if err := b.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		b,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := b.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		b,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) MarkWriteOnlyAttribute(value interface{}) interface{} {
	if err := b.validateMarkWriteOnlyAttributeParameters(value); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		b,
		"markWriteOnlyAttribute",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) MoveFromId(id *string) {
	if err := b.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"moveFromId",
		[]interface{}{id},
	)
}

func (b *jsiiProxy_BatchPool) MoveTo(moveTarget *string, index interface{}) {
	if err := b.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (b *jsiiProxy_BatchPool) MoveToId(id *string) {
	if err := b.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"moveToId",
		[]interface{}{id},
	)
}

func (b *jsiiProxy_BatchPool) OverrideLogicalId(newLogicalId *string) {
	if err := b.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (b *jsiiProxy_BatchPool) PutAutoScale(value *BatchPoolAutoScale) {
	if err := b.validatePutAutoScaleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putAutoScale",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutContainerConfiguration(value *BatchPoolContainerConfiguration) {
	if err := b.validatePutContainerConfigurationParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putContainerConfiguration",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutDataDisks(value interface{}) {
	if err := b.validatePutDataDisksParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putDataDisks",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutDiskEncryption(value interface{}) {
	if err := b.validatePutDiskEncryptionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putDiskEncryption",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutExtensions(value interface{}) {
	if err := b.validatePutExtensionsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putExtensions",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutFixedScale(value *BatchPoolFixedScale) {
	if err := b.validatePutFixedScaleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putFixedScale",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutIdentity(value *BatchPoolIdentity) {
	if err := b.validatePutIdentityParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putIdentity",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutMount(value interface{}) {
	if err := b.validatePutMountParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putMount",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutNetworkConfiguration(value *BatchPoolNetworkConfiguration) {
	if err := b.validatePutNetworkConfigurationParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putNetworkConfiguration",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutNodePlacement(value interface{}) {
	if err := b.validatePutNodePlacementParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putNodePlacement",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutSecurityProfile(value *BatchPoolSecurityProfile) {
	if err := b.validatePutSecurityProfileParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putSecurityProfile",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutStartTask(value *BatchPoolStartTask) {
	if err := b.validatePutStartTaskParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putStartTask",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutStorageImageReference(value *BatchPoolStorageImageReference) {
	if err := b.validatePutStorageImageReferenceParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putStorageImageReference",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutTaskSchedulingPolicy(value interface{}) {
	if err := b.validatePutTaskSchedulingPolicyParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putTaskSchedulingPolicy",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutTimeouts(value *BatchPoolTimeouts) {
	if err := b.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutUserAccounts(value interface{}) {
	if err := b.validatePutUserAccountsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putUserAccounts",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) PutWindows(value interface{}) {
	if err := b.validatePutWindowsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"putWindows",
		[]interface{}{value},
	)
}

func (b *jsiiProxy_BatchPool) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := b.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		b,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (b *jsiiProxy_BatchPool) ResetAutoScale() {
	_jsii_.InvokeVoid(
		b,
		"resetAutoScale",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetContainerConfiguration() {
	_jsii_.InvokeVoid(
		b,
		"resetContainerConfiguration",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetDataDisks() {
	_jsii_.InvokeVoid(
		b,
		"resetDataDisks",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetDiskEncryption() {
	_jsii_.InvokeVoid(
		b,
		"resetDiskEncryption",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetDisplayName() {
	_jsii_.InvokeVoid(
		b,
		"resetDisplayName",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetExtensions() {
	_jsii_.InvokeVoid(
		b,
		"resetExtensions",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetFixedScale() {
	_jsii_.InvokeVoid(
		b,
		"resetFixedScale",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetId() {
	_jsii_.InvokeVoid(
		b,
		"resetId",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetIdentity() {
	_jsii_.InvokeVoid(
		b,
		"resetIdentity",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetInterNodeCommunication() {
	_jsii_.InvokeVoid(
		b,
		"resetInterNodeCommunication",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetLicenseType() {
	_jsii_.InvokeVoid(
		b,
		"resetLicenseType",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetMaxTasksPerNode() {
	_jsii_.InvokeVoid(
		b,
		"resetMaxTasksPerNode",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetMetadata() {
	_jsii_.InvokeVoid(
		b,
		"resetMetadata",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetMount() {
	_jsii_.InvokeVoid(
		b,
		"resetMount",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetNetworkConfiguration() {
	_jsii_.InvokeVoid(
		b,
		"resetNetworkConfiguration",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetNodePlacement() {
	_jsii_.InvokeVoid(
		b,
		"resetNodePlacement",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetOsDiskPlacement() {
	_jsii_.InvokeVoid(
		b,
		"resetOsDiskPlacement",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		b,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetSecurityProfile() {
	_jsii_.InvokeVoid(
		b,
		"resetSecurityProfile",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetStartTask() {
	_jsii_.InvokeVoid(
		b,
		"resetStartTask",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetStopPendingResizeOperation() {
	_jsii_.InvokeVoid(
		b,
		"resetStopPendingResizeOperation",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetTargetNodeCommunicationMode() {
	_jsii_.InvokeVoid(
		b,
		"resetTargetNodeCommunicationMode",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetTaskSchedulingPolicy() {
	_jsii_.InvokeVoid(
		b,
		"resetTaskSchedulingPolicy",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetTimeouts() {
	_jsii_.InvokeVoid(
		b,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetUserAccounts() {
	_jsii_.InvokeVoid(
		b,
		"resetUserAccounts",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) ResetWindows() {
	_jsii_.InvokeVoid(
		b,
		"resetWindows",
		nil, // no parameters
	)
}

func (b *jsiiProxy_BatchPool) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		b,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		b,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		b,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		b,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		b,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		b,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (b *jsiiProxy_BatchPool) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		b,
		"with",
		args,
		&returns,
	)

	return returns
}

