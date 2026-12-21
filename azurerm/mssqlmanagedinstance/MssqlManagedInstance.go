// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqlmanagedinstance

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/mssqlmanagedinstance/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance azurerm_mssql_managed_instance}.
type MssqlManagedInstance interface {
	cdktn.TerraformResource
	AdministratorLogin() *string
	SetAdministratorLogin(val *string)
	AdministratorLoginInput() *string
	AdministratorLoginPassword() *string
	SetAdministratorLoginPassword(val *string)
	AdministratorLoginPasswordInput() *string
	AzureActiveDirectoryAdministrator() MssqlManagedInstanceAzureActiveDirectoryAdministratorOutputReference
	AzureActiveDirectoryAdministratorInput() *MssqlManagedInstanceAzureActiveDirectoryAdministrator
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	Collation() *string
	SetCollation(val *string)
	CollationInput() *string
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
	DatabaseFormat() *string
	SetDatabaseFormat(val *string)
	DatabaseFormatInput() *string
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	DnsZone() *string
	DnsZonePartnerId() *string
	SetDnsZonePartnerId(val *string)
	DnsZonePartnerIdInput() *string
	// Experimental.
	ForEach() cdktn.ITerraformIterator
	// Experimental.
	SetForEach(val cdktn.ITerraformIterator)
	Fqdn() *string
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	GeneralPurposeV2Enabled() interface{}
	SetGeneralPurposeV2Enabled(val interface{})
	GeneralPurposeV2EnabledInput() interface{}
	HybridSecondaryUsage() *string
	SetHybridSecondaryUsage(val *string)
	HybridSecondaryUsageInput() *string
	Id() *string
	SetId(val *string)
	Identity() MssqlManagedInstanceIdentityOutputReference
	IdentityInput() *MssqlManagedInstanceIdentity
	IdInput() *string
	LicenseType() *string
	SetLicenseType(val *string)
	LicenseTypeInput() *string
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	Location() *string
	SetLocation(val *string)
	LocationInput() *string
	MaintenanceConfigurationName() *string
	SetMaintenanceConfigurationName(val *string)
	MaintenanceConfigurationNameInput() *string
	MinimumTlsVersion() *string
	SetMinimumTlsVersion(val *string)
	MinimumTlsVersionInput() *string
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
	ProxyOverride() *string
	SetProxyOverride(val *string)
	ProxyOverrideInput() *string
	PublicDataEndpointEnabled() interface{}
	SetPublicDataEndpointEnabled(val interface{})
	PublicDataEndpointEnabledInput() interface{}
	// Experimental.
	RawOverrides() interface{}
	ResourceGroupName() *string
	SetResourceGroupName(val *string)
	ResourceGroupNameInput() *string
	ServicePrincipalType() *string
	SetServicePrincipalType(val *string)
	ServicePrincipalTypeInput() *string
	SkuName() *string
	SetSkuName(val *string)
	SkuNameInput() *string
	StorageAccountType() *string
	SetStorageAccountType(val *string)
	StorageAccountTypeInput() *string
	StorageIops() *float64
	SetStorageIops(val *float64)
	StorageIopsInput() *float64
	StorageSizeInGb() *float64
	SetStorageSizeInGb(val *float64)
	StorageSizeInGbInput() *float64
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
	Timeouts() MssqlManagedInstanceTimeoutsOutputReference
	TimeoutsInput() interface{}
	TimezoneId() *string
	SetTimezoneId(val *string)
	TimezoneIdInput() *string
	Vcores() *float64
	SetVcores(val *float64)
	VcoresInput() *float64
	ZoneRedundantEnabled() interface{}
	SetZoneRedundantEnabled(val interface{})
	ZoneRedundantEnabledInput() interface{}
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
	PutAzureActiveDirectoryAdministrator(value *MssqlManagedInstanceAzureActiveDirectoryAdministrator)
	PutIdentity(value *MssqlManagedInstanceIdentity)
	PutTimeouts(value *MssqlManagedInstanceTimeouts)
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
	ResetAdministratorLogin()
	ResetAdministratorLoginPassword()
	ResetAzureActiveDirectoryAdministrator()
	ResetCollation()
	ResetDatabaseFormat()
	ResetDnsZonePartnerId()
	ResetGeneralPurposeV2Enabled()
	ResetHybridSecondaryUsage()
	ResetId()
	ResetIdentity()
	ResetMaintenanceConfigurationName()
	ResetMinimumTlsVersion()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetProxyOverride()
	ResetPublicDataEndpointEnabled()
	ResetServicePrincipalType()
	ResetStorageAccountType()
	ResetStorageIops()
	ResetTags()
	ResetTimeouts()
	ResetTimezoneId()
	ResetZoneRedundantEnabled()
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

// The jsii proxy struct for MssqlManagedInstance
type jsiiProxy_MssqlManagedInstance struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_MssqlManagedInstance) AdministratorLogin() *string {
	var returns *string
	_jsii_.Get(
		j,
		"administratorLogin",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) AdministratorLoginInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"administratorLoginInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) AdministratorLoginPassword() *string {
	var returns *string
	_jsii_.Get(
		j,
		"administratorLoginPassword",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) AdministratorLoginPasswordInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"administratorLoginPasswordInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) AzureActiveDirectoryAdministrator() MssqlManagedInstanceAzureActiveDirectoryAdministratorOutputReference {
	var returns MssqlManagedInstanceAzureActiveDirectoryAdministratorOutputReference
	_jsii_.Get(
		j,
		"azureActiveDirectoryAdministrator",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) AzureActiveDirectoryAdministratorInput() *MssqlManagedInstanceAzureActiveDirectoryAdministrator {
	var returns *MssqlManagedInstanceAzureActiveDirectoryAdministrator
	_jsii_.Get(
		j,
		"azureActiveDirectoryAdministratorInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Collation() *string {
	var returns *string
	_jsii_.Get(
		j,
		"collation",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) CollationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"collationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) DatabaseFormat() *string {
	var returns *string
	_jsii_.Get(
		j,
		"databaseFormat",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) DatabaseFormatInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"databaseFormatInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) DnsZone() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dnsZone",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) DnsZonePartnerId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dnsZonePartnerId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) DnsZonePartnerIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dnsZonePartnerIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Fqdn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqdn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) GeneralPurposeV2Enabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"generalPurposeV2Enabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) GeneralPurposeV2EnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"generalPurposeV2EnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) HybridSecondaryUsage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"hybridSecondaryUsage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) HybridSecondaryUsageInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"hybridSecondaryUsageInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Identity() MssqlManagedInstanceIdentityOutputReference {
	var returns MssqlManagedInstanceIdentityOutputReference
	_jsii_.Get(
		j,
		"identity",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) IdentityInput() *MssqlManagedInstanceIdentity {
	var returns *MssqlManagedInstanceIdentity
	_jsii_.Get(
		j,
		"identityInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) LicenseType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"licenseType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) LicenseTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"licenseTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) MaintenanceConfigurationName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"maintenanceConfigurationName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) MaintenanceConfigurationNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"maintenanceConfigurationNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) MinimumTlsVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"minimumTlsVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) MinimumTlsVersionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"minimumTlsVersionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) NameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) ProxyOverride() *string {
	var returns *string
	_jsii_.Get(
		j,
		"proxyOverride",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) ProxyOverrideInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"proxyOverrideInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) PublicDataEndpointEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"publicDataEndpointEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) PublicDataEndpointEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"publicDataEndpointEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) ResourceGroupName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) ResourceGroupNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) ServicePrincipalType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"servicePrincipalType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) ServicePrincipalTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"servicePrincipalTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) SkuName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"skuName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) SkuNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"skuNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) StorageAccountType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"storageAccountType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) StorageAccountTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"storageAccountTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) StorageIops() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"storageIops",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) StorageIopsInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"storageIopsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) StorageSizeInGb() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"storageSizeInGb",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) StorageSizeInGbInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"storageSizeInGbInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) SubnetId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"subnetId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) SubnetIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"subnetIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Tags() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) TagsInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"tagsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Timeouts() MssqlManagedInstanceTimeoutsOutputReference {
	var returns MssqlManagedInstanceTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) TimezoneId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"timezoneId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) TimezoneIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"timezoneIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) Vcores() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"vcores",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) VcoresInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"vcoresInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) ZoneRedundantEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"zoneRedundantEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MssqlManagedInstance) ZoneRedundantEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"zoneRedundantEnabledInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance azurerm_mssql_managed_instance} Resource.
func NewMssqlManagedInstance(scope constructs.Construct, id *string, config *MssqlManagedInstanceConfig) MssqlManagedInstance {
	_init_.Initialize()

	if err := validateNewMssqlManagedInstanceParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_MssqlManagedInstance{}

	_jsii_.Create(
		"@cdktn/provider-azurerm.mssqlManagedInstance.MssqlManagedInstance",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_managed_instance azurerm_mssql_managed_instance} Resource.
func NewMssqlManagedInstance_Override(m MssqlManagedInstance, scope constructs.Construct, id *string, config *MssqlManagedInstanceConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-azurerm.mssqlManagedInstance.MssqlManagedInstance",
		[]interface{}{scope, id, config},
		m,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetAdministratorLogin(val *string) {
	if err := j.validateSetAdministratorLoginParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"administratorLogin",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetAdministratorLoginPassword(val *string) {
	if err := j.validateSetAdministratorLoginPasswordParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"administratorLoginPassword",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetCollation(val *string) {
	if err := j.validateSetCollationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"collation",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetDatabaseFormat(val *string) {
	if err := j.validateSetDatabaseFormatParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"databaseFormat",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetDnsZonePartnerId(val *string) {
	if err := j.validateSetDnsZonePartnerIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"dnsZonePartnerId",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetGeneralPurposeV2Enabled(val interface{}) {
	if err := j.validateSetGeneralPurposeV2EnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"generalPurposeV2Enabled",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetHybridSecondaryUsage(val *string) {
	if err := j.validateSetHybridSecondaryUsageParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"hybridSecondaryUsage",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetLicenseType(val *string) {
	if err := j.validateSetLicenseTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"licenseType",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetMaintenanceConfigurationName(val *string) {
	if err := j.validateSetMaintenanceConfigurationNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"maintenanceConfigurationName",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetMinimumTlsVersion(val *string) {
	if err := j.validateSetMinimumTlsVersionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"minimumTlsVersion",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetProxyOverride(val *string) {
	if err := j.validateSetProxyOverrideParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"proxyOverride",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetPublicDataEndpointEnabled(val interface{}) {
	if err := j.validateSetPublicDataEndpointEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"publicDataEndpointEnabled",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetResourceGroupName(val *string) {
	if err := j.validateSetResourceGroupNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"resourceGroupName",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetServicePrincipalType(val *string) {
	if err := j.validateSetServicePrincipalTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"servicePrincipalType",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetSkuName(val *string) {
	if err := j.validateSetSkuNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"skuName",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetStorageAccountType(val *string) {
	if err := j.validateSetStorageAccountTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"storageAccountType",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetStorageIops(val *float64) {
	if err := j.validateSetStorageIopsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"storageIops",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetStorageSizeInGb(val *float64) {
	if err := j.validateSetStorageSizeInGbParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"storageSizeInGb",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetSubnetId(val *string) {
	if err := j.validateSetSubnetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"subnetId",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetTags(val *map[string]*string) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetTimezoneId(val *string) {
	if err := j.validateSetTimezoneIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"timezoneId",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetVcores(val *float64) {
	if err := j.validateSetVcoresParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"vcores",
		val,
	)
}

func (j *jsiiProxy_MssqlManagedInstance)SetZoneRedundantEnabled(val interface{}) {
	if err := j.validateSetZoneRedundantEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"zoneRedundantEnabled",
		val,
	)
}

// Generates CDKTN code for importing a MssqlManagedInstance resource upon running "cdktn plan <stack-name>".
func MssqlManagedInstance_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateMssqlManagedInstance_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.mssqlManagedInstance.MssqlManagedInstance",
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
func MssqlManagedInstance_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateMssqlManagedInstance_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.mssqlManagedInstance.MssqlManagedInstance",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func MssqlManagedInstance_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateMssqlManagedInstance_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.mssqlManagedInstance.MssqlManagedInstance",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func MssqlManagedInstance_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateMssqlManagedInstance_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.mssqlManagedInstance.MssqlManagedInstance",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func MssqlManagedInstance_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-azurerm.mssqlManagedInstance.MssqlManagedInstance",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := m.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) AddMoveTarget(moveTarget *string) {
	if err := m.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) AddOverride(path *string, value interface{}) {
	if err := m.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := m.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		m,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := m.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		m,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := m.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		m,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := m.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		m,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := m.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		m,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := m.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		m,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := m.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		m,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) GetStringAttribute(terraformAttribute *string) *string {
	if err := m.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		m,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := m.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		m,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		m,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := m.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) InstanceFqn(key interface{}) *string {
	if err := m.validateInstanceFqnParameters(key); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		m,
		"instanceFqn",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := m.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		m,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) MarkWriteOnlyAttribute(value interface{}) interface{} {
	if err := m.validateMarkWriteOnlyAttributeParameters(value); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		m,
		"markWriteOnlyAttribute",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) MoveFromId(id *string) {
	if err := m.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"moveFromId",
		[]interface{}{id},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) MoveTo(moveTarget *string, index interface{}) {
	if err := m.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) MoveToId(id *string) {
	if err := m.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"moveToId",
		[]interface{}{id},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) OverrideLogicalId(newLogicalId *string) {
	if err := m.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) PutAzureActiveDirectoryAdministrator(value *MssqlManagedInstanceAzureActiveDirectoryAdministrator) {
	if err := m.validatePutAzureActiveDirectoryAdministratorParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putAzureActiveDirectoryAdministrator",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) PutIdentity(value *MssqlManagedInstanceIdentity) {
	if err := m.validatePutIdentityParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putIdentity",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) PutTimeouts(value *MssqlManagedInstanceTimeouts) {
	if err := m.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := m.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetAdministratorLogin() {
	_jsii_.InvokeVoid(
		m,
		"resetAdministratorLogin",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetAdministratorLoginPassword() {
	_jsii_.InvokeVoid(
		m,
		"resetAdministratorLoginPassword",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetAzureActiveDirectoryAdministrator() {
	_jsii_.InvokeVoid(
		m,
		"resetAzureActiveDirectoryAdministrator",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetCollation() {
	_jsii_.InvokeVoid(
		m,
		"resetCollation",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetDatabaseFormat() {
	_jsii_.InvokeVoid(
		m,
		"resetDatabaseFormat",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetDnsZonePartnerId() {
	_jsii_.InvokeVoid(
		m,
		"resetDnsZonePartnerId",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetGeneralPurposeV2Enabled() {
	_jsii_.InvokeVoid(
		m,
		"resetGeneralPurposeV2Enabled",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetHybridSecondaryUsage() {
	_jsii_.InvokeVoid(
		m,
		"resetHybridSecondaryUsage",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetId() {
	_jsii_.InvokeVoid(
		m,
		"resetId",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetIdentity() {
	_jsii_.InvokeVoid(
		m,
		"resetIdentity",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetMaintenanceConfigurationName() {
	_jsii_.InvokeVoid(
		m,
		"resetMaintenanceConfigurationName",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetMinimumTlsVersion() {
	_jsii_.InvokeVoid(
		m,
		"resetMinimumTlsVersion",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		m,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetProxyOverride() {
	_jsii_.InvokeVoid(
		m,
		"resetProxyOverride",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetPublicDataEndpointEnabled() {
	_jsii_.InvokeVoid(
		m,
		"resetPublicDataEndpointEnabled",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetServicePrincipalType() {
	_jsii_.InvokeVoid(
		m,
		"resetServicePrincipalType",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetStorageAccountType() {
	_jsii_.InvokeVoid(
		m,
		"resetStorageAccountType",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetStorageIops() {
	_jsii_.InvokeVoid(
		m,
		"resetStorageIops",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetTags() {
	_jsii_.InvokeVoid(
		m,
		"resetTags",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetTimeouts() {
	_jsii_.InvokeVoid(
		m,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetTimezoneId() {
	_jsii_.InvokeVoid(
		m,
		"resetTimezoneId",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) ResetZoneRedundantEnabled() {
	_jsii_.InvokeVoid(
		m,
		"resetZoneRedundantEnabled",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MssqlManagedInstance) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		m,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		m,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		m,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		m,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		m,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		m,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MssqlManagedInstance) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		m,
		"with",
		args,
		&returns,
	)

	return returns
}

