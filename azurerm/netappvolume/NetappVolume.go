// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package netappvolume

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/netappvolume/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume azurerm_netapp_volume}.
type NetappVolume interface {
	cdktn.TerraformResource
	AcceptGrowCapacityPoolForShortTermCloneSplit() *string
	SetAcceptGrowCapacityPoolForShortTermCloneSplit(val *string)
	AcceptGrowCapacityPoolForShortTermCloneSplitInput() *string
	AccountName() *string
	SetAccountName(val *string)
	AccountNameInput() *string
	AzureVmwareDataStoreEnabled() interface{}
	SetAzureVmwareDataStoreEnabled(val interface{})
	AzureVmwareDataStoreEnabledInput() interface{}
	BreakthroughModeEnabled() interface{}
	SetBreakthroughModeEnabled(val interface{})
	BreakthroughModeEnabledInput() interface{}
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	// Experimental.
	Connection() interface{}
	// Experimental.
	SetConnection(val interface{})
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	CoolAccess() NetappVolumeCoolAccessOutputReference
	CoolAccessInput() *NetappVolumeCoolAccess
	// Experimental.
	Count() interface{}
	// Experimental.
	SetCount(val interface{})
	CreateFromSnapshotResourceId() *string
	SetCreateFromSnapshotResourceId(val *string)
	CreateFromSnapshotResourceIdInput() *string
	DataProtectionAdvancedRansomware() NetappVolumeDataProtectionAdvancedRansomwareOutputReference
	DataProtectionAdvancedRansomwareInput() *NetappVolumeDataProtectionAdvancedRansomware
	DataProtectionBackupPolicy() NetappVolumeDataProtectionBackupPolicyOutputReference
	DataProtectionBackupPolicyInput() *NetappVolumeDataProtectionBackupPolicy
	DataProtectionReplication() NetappVolumeDataProtectionReplicationOutputReference
	DataProtectionReplicationInput() *NetappVolumeDataProtectionReplication
	DataProtectionSnapshotPolicy() NetappVolumeDataProtectionSnapshotPolicyOutputReference
	DataProtectionSnapshotPolicyInput() *NetappVolumeDataProtectionSnapshotPolicy
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	EncryptionKeySource() *string
	SetEncryptionKeySource(val *string)
	EncryptionKeySourceInput() *string
	ExportPolicyRule() NetappVolumeExportPolicyRuleList
	ExportPolicyRuleInput() interface{}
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
	KerberosEnabled() interface{}
	SetKerberosEnabled(val interface{})
	KerberosEnabledInput() interface{}
	KeyVaultPrivateEndpointId() *string
	SetKeyVaultPrivateEndpointId(val *string)
	KeyVaultPrivateEndpointIdInput() *string
	LargeVolumeEnabled() interface{}
	SetLargeVolumeEnabled(val interface{})
	LargeVolumeEnabledInput() interface{}
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	Location() *string
	SetLocation(val *string)
	LocationInput() *string
	MountTarget() NetappVolumeMountTargetList
	Name() *string
	SetName(val *string)
	NameInput() *string
	NetworkFeatures() *string
	SetNetworkFeatures(val *string)
	NetworkFeaturesInput() *string
	// The tree node.
	Node() constructs.Node
	PoolName() *string
	SetPoolName(val *string)
	PoolNameInput() *string
	Protocols() *[]*string
	SetProtocols(val *[]*string)
	ProtocolsInput() *[]*string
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
	SecurityStyle() *string
	SetSecurityStyle(val *string)
	SecurityStyleInput() *string
	ServiceLevel() *string
	SetServiceLevel(val *string)
	ServiceLevelInput() *string
	Smb3ProtocolEncryptionEnabled() interface{}
	SetSmb3ProtocolEncryptionEnabled(val interface{})
	Smb3ProtocolEncryptionEnabledInput() interface{}
	SmbAccessBasedEnumerationEnabled() interface{}
	SetSmbAccessBasedEnumerationEnabled(val interface{})
	SmbAccessBasedEnumerationEnabledInput() interface{}
	SmbContinuousAvailabilityEnabled() interface{}
	SetSmbContinuousAvailabilityEnabled(val interface{})
	SmbContinuousAvailabilityEnabledInput() interface{}
	SmbNonBrowsableEnabled() interface{}
	SetSmbNonBrowsableEnabled(val interface{})
	SmbNonBrowsableEnabledInput() interface{}
	SnapshotDirectoryVisible() interface{}
	SetSnapshotDirectoryVisible(val interface{})
	SnapshotDirectoryVisibleInput() interface{}
	StorageQuotaInGb() *float64
	SetStorageQuotaInGb(val *float64)
	StorageQuotaInGbInput() *float64
	SubnetId() *string
	SetSubnetId(val *string)
	SubnetIdInput() *string
	Tags() *map[string]*string
	SetTags(val *map[string]*string)
	TagsInput() *map[string]*string
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	ThroughputInMibps() *float64
	SetThroughputInMibps(val *float64)
	ThroughputInMibpsInput() *float64
	Timeouts() NetappVolumeTimeoutsOutputReference
	TimeoutsInput() interface{}
	UnixPermissions() *string
	SetUnixPermissions(val *string)
	UnixPermissionsInput() *string
	VolumePath() *string
	SetVolumePath(val *string)
	VolumePathInput() *string
	Zone() *string
	SetZone(val *string)
	ZoneInput() *string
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
	PutCoolAccess(value *NetappVolumeCoolAccess)
	PutDataProtectionAdvancedRansomware(value *NetappVolumeDataProtectionAdvancedRansomware)
	PutDataProtectionBackupPolicy(value *NetappVolumeDataProtectionBackupPolicy)
	PutDataProtectionReplication(value *NetappVolumeDataProtectionReplication)
	PutDataProtectionSnapshotPolicy(value *NetappVolumeDataProtectionSnapshotPolicy)
	PutExportPolicyRule(value interface{})
	PutTimeouts(value *NetappVolumeTimeouts)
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
	ResetAcceptGrowCapacityPoolForShortTermCloneSplit()
	ResetAzureVmwareDataStoreEnabled()
	ResetBreakthroughModeEnabled()
	ResetCoolAccess()
	ResetCreateFromSnapshotResourceId()
	ResetDataProtectionAdvancedRansomware()
	ResetDataProtectionBackupPolicy()
	ResetDataProtectionReplication()
	ResetDataProtectionSnapshotPolicy()
	ResetEncryptionKeySource()
	ResetExportPolicyRule()
	ResetId()
	ResetKerberosEnabled()
	ResetKeyVaultPrivateEndpointId()
	ResetLargeVolumeEnabled()
	ResetNetworkFeatures()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetProtocols()
	ResetSecurityStyle()
	ResetSmb3ProtocolEncryptionEnabled()
	ResetSmbAccessBasedEnumerationEnabled()
	ResetSmbContinuousAvailabilityEnabled()
	ResetSmbNonBrowsableEnabled()
	ResetSnapshotDirectoryVisible()
	ResetTags()
	ResetThroughputInMibps()
	ResetTimeouts()
	ResetUnixPermissions()
	ResetZone()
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

// The jsii proxy struct for NetappVolume
type jsiiProxy_NetappVolume struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_NetappVolume) AcceptGrowCapacityPoolForShortTermCloneSplit() *string {
	var returns *string
	_jsii_.Get(
		j,
		"acceptGrowCapacityPoolForShortTermCloneSplit",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) AcceptGrowCapacityPoolForShortTermCloneSplitInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"acceptGrowCapacityPoolForShortTermCloneSplitInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) AccountName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accountName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) AccountNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accountNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) AzureVmwareDataStoreEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"azureVmwareDataStoreEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) AzureVmwareDataStoreEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"azureVmwareDataStoreEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) BreakthroughModeEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"breakthroughModeEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) BreakthroughModeEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"breakthroughModeEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) CoolAccess() NetappVolumeCoolAccessOutputReference {
	var returns NetappVolumeCoolAccessOutputReference
	_jsii_.Get(
		j,
		"coolAccess",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) CoolAccessInput() *NetappVolumeCoolAccess {
	var returns *NetappVolumeCoolAccess
	_jsii_.Get(
		j,
		"coolAccessInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) CreateFromSnapshotResourceId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createFromSnapshotResourceId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) CreateFromSnapshotResourceIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createFromSnapshotResourceIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) DataProtectionAdvancedRansomware() NetappVolumeDataProtectionAdvancedRansomwareOutputReference {
	var returns NetappVolumeDataProtectionAdvancedRansomwareOutputReference
	_jsii_.Get(
		j,
		"dataProtectionAdvancedRansomware",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) DataProtectionAdvancedRansomwareInput() *NetappVolumeDataProtectionAdvancedRansomware {
	var returns *NetappVolumeDataProtectionAdvancedRansomware
	_jsii_.Get(
		j,
		"dataProtectionAdvancedRansomwareInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) DataProtectionBackupPolicy() NetappVolumeDataProtectionBackupPolicyOutputReference {
	var returns NetappVolumeDataProtectionBackupPolicyOutputReference
	_jsii_.Get(
		j,
		"dataProtectionBackupPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) DataProtectionBackupPolicyInput() *NetappVolumeDataProtectionBackupPolicy {
	var returns *NetappVolumeDataProtectionBackupPolicy
	_jsii_.Get(
		j,
		"dataProtectionBackupPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) DataProtectionReplication() NetappVolumeDataProtectionReplicationOutputReference {
	var returns NetappVolumeDataProtectionReplicationOutputReference
	_jsii_.Get(
		j,
		"dataProtectionReplication",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) DataProtectionReplicationInput() *NetappVolumeDataProtectionReplication {
	var returns *NetappVolumeDataProtectionReplication
	_jsii_.Get(
		j,
		"dataProtectionReplicationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) DataProtectionSnapshotPolicy() NetappVolumeDataProtectionSnapshotPolicyOutputReference {
	var returns NetappVolumeDataProtectionSnapshotPolicyOutputReference
	_jsii_.Get(
		j,
		"dataProtectionSnapshotPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) DataProtectionSnapshotPolicyInput() *NetappVolumeDataProtectionSnapshotPolicy {
	var returns *NetappVolumeDataProtectionSnapshotPolicy
	_jsii_.Get(
		j,
		"dataProtectionSnapshotPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) EncryptionKeySource() *string {
	var returns *string
	_jsii_.Get(
		j,
		"encryptionKeySource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) EncryptionKeySourceInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"encryptionKeySourceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ExportPolicyRule() NetappVolumeExportPolicyRuleList {
	var returns NetappVolumeExportPolicyRuleList
	_jsii_.Get(
		j,
		"exportPolicyRule",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ExportPolicyRuleInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"exportPolicyRuleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) KerberosEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"kerberosEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) KerberosEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"kerberosEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) KeyVaultPrivateEndpointId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"keyVaultPrivateEndpointId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) KeyVaultPrivateEndpointIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"keyVaultPrivateEndpointIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) LargeVolumeEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"largeVolumeEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) LargeVolumeEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"largeVolumeEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) MountTarget() NetappVolumeMountTargetList {
	var returns NetappVolumeMountTargetList
	_jsii_.Get(
		j,
		"mountTarget",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) NameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) NetworkFeatures() *string {
	var returns *string
	_jsii_.Get(
		j,
		"networkFeatures",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) NetworkFeaturesInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"networkFeaturesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) PoolName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"poolName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) PoolNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"poolNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Protocols() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"protocols",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ProtocolsInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"protocolsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ResourceGroupName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ResourceGroupNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SecurityStyle() *string {
	var returns *string
	_jsii_.Get(
		j,
		"securityStyle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SecurityStyleInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"securityStyleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ServiceLevel() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceLevel",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ServiceLevelInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceLevelInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Smb3ProtocolEncryptionEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"smb3ProtocolEncryptionEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Smb3ProtocolEncryptionEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"smb3ProtocolEncryptionEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SmbAccessBasedEnumerationEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"smbAccessBasedEnumerationEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SmbAccessBasedEnumerationEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"smbAccessBasedEnumerationEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SmbContinuousAvailabilityEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"smbContinuousAvailabilityEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SmbContinuousAvailabilityEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"smbContinuousAvailabilityEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SmbNonBrowsableEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"smbNonBrowsableEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SmbNonBrowsableEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"smbNonBrowsableEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SnapshotDirectoryVisible() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"snapshotDirectoryVisible",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SnapshotDirectoryVisibleInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"snapshotDirectoryVisibleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) StorageQuotaInGb() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"storageQuotaInGb",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) StorageQuotaInGbInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"storageQuotaInGbInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SubnetId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"subnetId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) SubnetIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"subnetIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Tags() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) TagsInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"tagsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ThroughputInMibps() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"throughputInMibps",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ThroughputInMibpsInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"throughputInMibpsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Timeouts() NetappVolumeTimeoutsOutputReference {
	var returns NetappVolumeTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) UnixPermissions() *string {
	var returns *string
	_jsii_.Get(
		j,
		"unixPermissions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) UnixPermissionsInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"unixPermissionsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) VolumePath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"volumePath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) VolumePathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"volumePathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) Zone() *string {
	var returns *string
	_jsii_.Get(
		j,
		"zone",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NetappVolume) ZoneInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"zoneInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume azurerm_netapp_volume} Resource.
func NewNetappVolume(scope constructs.Construct, id *string, config *NetappVolumeConfig) NetappVolume {
	_init_.Initialize()

	if err := validateNewNetappVolumeParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_NetappVolume{}

	_jsii_.Create(
		"@cdktn/provider-azurerm.netappVolume.NetappVolume",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume azurerm_netapp_volume} Resource.
func NewNetappVolume_Override(n NetappVolume, scope constructs.Construct, id *string, config *NetappVolumeConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-azurerm.netappVolume.NetappVolume",
		[]interface{}{scope, id, config},
		n,
	)
}

func (j *jsiiProxy_NetappVolume)SetAcceptGrowCapacityPoolForShortTermCloneSplit(val *string) {
	if err := j.validateSetAcceptGrowCapacityPoolForShortTermCloneSplitParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"acceptGrowCapacityPoolForShortTermCloneSplit",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetAccountName(val *string) {
	if err := j.validateSetAccountNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"accountName",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetAzureVmwareDataStoreEnabled(val interface{}) {
	if err := j.validateSetAzureVmwareDataStoreEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"azureVmwareDataStoreEnabled",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetBreakthroughModeEnabled(val interface{}) {
	if err := j.validateSetBreakthroughModeEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"breakthroughModeEnabled",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetCreateFromSnapshotResourceId(val *string) {
	if err := j.validateSetCreateFromSnapshotResourceIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"createFromSnapshotResourceId",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetEncryptionKeySource(val *string) {
	if err := j.validateSetEncryptionKeySourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"encryptionKeySource",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetKerberosEnabled(val interface{}) {
	if err := j.validateSetKerberosEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"kerberosEnabled",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetKeyVaultPrivateEndpointId(val *string) {
	if err := j.validateSetKeyVaultPrivateEndpointIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"keyVaultPrivateEndpointId",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetLargeVolumeEnabled(val interface{}) {
	if err := j.validateSetLargeVolumeEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"largeVolumeEnabled",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetNetworkFeatures(val *string) {
	if err := j.validateSetNetworkFeaturesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"networkFeatures",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetPoolName(val *string) {
	if err := j.validateSetPoolNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"poolName",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetProtocols(val *[]*string) {
	if err := j.validateSetProtocolsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"protocols",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetResourceGroupName(val *string) {
	if err := j.validateSetResourceGroupNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"resourceGroupName",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetSecurityStyle(val *string) {
	if err := j.validateSetSecurityStyleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"securityStyle",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetServiceLevel(val *string) {
	if err := j.validateSetServiceLevelParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"serviceLevel",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetSmb3ProtocolEncryptionEnabled(val interface{}) {
	if err := j.validateSetSmb3ProtocolEncryptionEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"smb3ProtocolEncryptionEnabled",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetSmbAccessBasedEnumerationEnabled(val interface{}) {
	if err := j.validateSetSmbAccessBasedEnumerationEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"smbAccessBasedEnumerationEnabled",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetSmbContinuousAvailabilityEnabled(val interface{}) {
	if err := j.validateSetSmbContinuousAvailabilityEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"smbContinuousAvailabilityEnabled",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetSmbNonBrowsableEnabled(val interface{}) {
	if err := j.validateSetSmbNonBrowsableEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"smbNonBrowsableEnabled",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetSnapshotDirectoryVisible(val interface{}) {
	if err := j.validateSetSnapshotDirectoryVisibleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"snapshotDirectoryVisible",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetStorageQuotaInGb(val *float64) {
	if err := j.validateSetStorageQuotaInGbParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"storageQuotaInGb",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetSubnetId(val *string) {
	if err := j.validateSetSubnetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"subnetId",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetTags(val *map[string]*string) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetThroughputInMibps(val *float64) {
	if err := j.validateSetThroughputInMibpsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"throughputInMibps",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetUnixPermissions(val *string) {
	if err := j.validateSetUnixPermissionsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"unixPermissions",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetVolumePath(val *string) {
	if err := j.validateSetVolumePathParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"volumePath",
		val,
	)
}

func (j *jsiiProxy_NetappVolume)SetZone(val *string) {
	if err := j.validateSetZoneParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"zone",
		val,
	)
}

// Generates CDKTN code for importing a NetappVolume resource upon running "cdktn plan <stack-name>".
func NetappVolume_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateNetappVolume_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.netappVolume.NetappVolume",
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
func NetappVolume_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateNetappVolume_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.netappVolume.NetappVolume",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func NetappVolume_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateNetappVolume_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.netappVolume.NetappVolume",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func NetappVolume_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateNetappVolume_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.netappVolume.NetappVolume",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func NetappVolume_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-azurerm.netappVolume.NetappVolume",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (n *jsiiProxy_NetappVolume) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := n.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (n *jsiiProxy_NetappVolume) AddMoveTarget(moveTarget *string) {
	if err := n.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (n *jsiiProxy_NetappVolume) AddOverride(path *string, value interface{}) {
	if err := n.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (n *jsiiProxy_NetappVolume) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := n.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		n,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := n.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		n,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := n.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		n,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := n.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		n,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := n.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		n,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := n.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		n,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := n.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		n,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) GetStringAttribute(terraformAttribute *string) *string {
	if err := n.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		n,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := n.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		n,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		n,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := n.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (n *jsiiProxy_NetappVolume) InstanceFqn(key interface{}) *string {
	if err := n.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		n,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := n.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		n,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) MarkWriteOnlyAttribute(value interface{}) interface{} {
	if err := n.validateMarkWriteOnlyAttributeParameters(value); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		n,
		"markWriteOnlyAttribute",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) MoveFromId(id *string) {
	if err := n.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"moveFromId",
		[]interface{}{id},
	)
}

func (n *jsiiProxy_NetappVolume) MoveTo(moveTarget *string, index interface{}) {
	if err := n.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (n *jsiiProxy_NetappVolume) MoveToId(id *string) {
	if err := n.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"moveToId",
		[]interface{}{id},
	)
}

func (n *jsiiProxy_NetappVolume) OverrideLogicalId(newLogicalId *string) {
	if err := n.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (n *jsiiProxy_NetappVolume) PutCoolAccess(value *NetappVolumeCoolAccess) {
	if err := n.validatePutCoolAccessParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putCoolAccess",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NetappVolume) PutDataProtectionAdvancedRansomware(value *NetappVolumeDataProtectionAdvancedRansomware) {
	if err := n.validatePutDataProtectionAdvancedRansomwareParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putDataProtectionAdvancedRansomware",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NetappVolume) PutDataProtectionBackupPolicy(value *NetappVolumeDataProtectionBackupPolicy) {
	if err := n.validatePutDataProtectionBackupPolicyParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putDataProtectionBackupPolicy",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NetappVolume) PutDataProtectionReplication(value *NetappVolumeDataProtectionReplication) {
	if err := n.validatePutDataProtectionReplicationParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putDataProtectionReplication",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NetappVolume) PutDataProtectionSnapshotPolicy(value *NetappVolumeDataProtectionSnapshotPolicy) {
	if err := n.validatePutDataProtectionSnapshotPolicyParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putDataProtectionSnapshotPolicy",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NetappVolume) PutExportPolicyRule(value interface{}) {
	if err := n.validatePutExportPolicyRuleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putExportPolicyRule",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NetappVolume) PutTimeouts(value *NetappVolumeTimeouts) {
	if err := n.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (n *jsiiProxy_NetappVolume) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := n.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		n,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (n *jsiiProxy_NetappVolume) ResetAcceptGrowCapacityPoolForShortTermCloneSplit() {
	_jsii_.InvokeVoid(
		n,
		"resetAcceptGrowCapacityPoolForShortTermCloneSplit",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetAzureVmwareDataStoreEnabled() {
	_jsii_.InvokeVoid(
		n,
		"resetAzureVmwareDataStoreEnabled",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetBreakthroughModeEnabled() {
	_jsii_.InvokeVoid(
		n,
		"resetBreakthroughModeEnabled",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetCoolAccess() {
	_jsii_.InvokeVoid(
		n,
		"resetCoolAccess",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetCreateFromSnapshotResourceId() {
	_jsii_.InvokeVoid(
		n,
		"resetCreateFromSnapshotResourceId",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetDataProtectionAdvancedRansomware() {
	_jsii_.InvokeVoid(
		n,
		"resetDataProtectionAdvancedRansomware",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetDataProtectionBackupPolicy() {
	_jsii_.InvokeVoid(
		n,
		"resetDataProtectionBackupPolicy",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetDataProtectionReplication() {
	_jsii_.InvokeVoid(
		n,
		"resetDataProtectionReplication",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetDataProtectionSnapshotPolicy() {
	_jsii_.InvokeVoid(
		n,
		"resetDataProtectionSnapshotPolicy",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetEncryptionKeySource() {
	_jsii_.InvokeVoid(
		n,
		"resetEncryptionKeySource",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetExportPolicyRule() {
	_jsii_.InvokeVoid(
		n,
		"resetExportPolicyRule",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetId() {
	_jsii_.InvokeVoid(
		n,
		"resetId",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetKerberosEnabled() {
	_jsii_.InvokeVoid(
		n,
		"resetKerberosEnabled",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetKeyVaultPrivateEndpointId() {
	_jsii_.InvokeVoid(
		n,
		"resetKeyVaultPrivateEndpointId",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetLargeVolumeEnabled() {
	_jsii_.InvokeVoid(
		n,
		"resetLargeVolumeEnabled",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetNetworkFeatures() {
	_jsii_.InvokeVoid(
		n,
		"resetNetworkFeatures",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		n,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetProtocols() {
	_jsii_.InvokeVoid(
		n,
		"resetProtocols",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetSecurityStyle() {
	_jsii_.InvokeVoid(
		n,
		"resetSecurityStyle",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetSmb3ProtocolEncryptionEnabled() {
	_jsii_.InvokeVoid(
		n,
		"resetSmb3ProtocolEncryptionEnabled",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetSmbAccessBasedEnumerationEnabled() {
	_jsii_.InvokeVoid(
		n,
		"resetSmbAccessBasedEnumerationEnabled",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetSmbContinuousAvailabilityEnabled() {
	_jsii_.InvokeVoid(
		n,
		"resetSmbContinuousAvailabilityEnabled",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetSmbNonBrowsableEnabled() {
	_jsii_.InvokeVoid(
		n,
		"resetSmbNonBrowsableEnabled",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetSnapshotDirectoryVisible() {
	_jsii_.InvokeVoid(
		n,
		"resetSnapshotDirectoryVisible",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetTags() {
	_jsii_.InvokeVoid(
		n,
		"resetTags",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetThroughputInMibps() {
	_jsii_.InvokeVoid(
		n,
		"resetThroughputInMibps",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetTimeouts() {
	_jsii_.InvokeVoid(
		n,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetUnixPermissions() {
	_jsii_.InvokeVoid(
		n,
		"resetUnixPermissions",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) ResetZone() {
	_jsii_.InvokeVoid(
		n,
		"resetZone",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NetappVolume) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		n,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		n,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		n,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		n,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		n,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		n,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NetappVolume) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		n,
		"with",
		args,
		&returns,
	)

	return returns
}

