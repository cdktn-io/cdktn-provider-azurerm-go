// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package monitoractiongroup

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/monitoractiongroup/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group azurerm_monitor_action_group}.
type MonitorActionGroup interface {
	cdktn.TerraformResource
	ArmRoleReceiver() MonitorActionGroupArmRoleReceiverList
	ArmRoleReceiverInput() interface{}
	AutomationRunbookReceiver() MonitorActionGroupAutomationRunbookReceiverList
	AutomationRunbookReceiverInput() interface{}
	AzureAppPushReceiver() MonitorActionGroupAzureAppPushReceiverList
	AzureAppPushReceiverInput() interface{}
	AzureFunctionReceiver() MonitorActionGroupAzureFunctionReceiverList
	AzureFunctionReceiverInput() interface{}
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
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	EmailReceiver() MonitorActionGroupEmailReceiverList
	EmailReceiverInput() interface{}
	Enabled() interface{}
	SetEnabled(val interface{})
	EnabledInput() interface{}
	EventHubReceiver() MonitorActionGroupEventHubReceiverList
	EventHubReceiverInput() interface{}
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
	ItsmReceiver() MonitorActionGroupItsmReceiverList
	ItsmReceiverInput() interface{}
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	Location() *string
	SetLocation(val *string)
	LocationInput() *string
	LogicAppReceiver() MonitorActionGroupLogicAppReceiverList
	LogicAppReceiverInput() interface{}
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
	ResourceGroupName() *string
	SetResourceGroupName(val *string)
	ResourceGroupNameInput() *string
	ShortName() *string
	SetShortName(val *string)
	ShortNameInput() *string
	SmsReceiver() MonitorActionGroupSmsReceiverList
	SmsReceiverInput() interface{}
	Tags() *map[string]*string
	SetTags(val *map[string]*string)
	TagsInput() *map[string]*string
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Timeouts() MonitorActionGroupTimeoutsOutputReference
	TimeoutsInput() interface{}
	VoiceReceiver() MonitorActionGroupVoiceReceiverList
	VoiceReceiverInput() interface{}
	WebhookReceiver() MonitorActionGroupWebhookReceiverList
	WebhookReceiverInput() interface{}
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
	PutArmRoleReceiver(value interface{})
	PutAutomationRunbookReceiver(value interface{})
	PutAzureAppPushReceiver(value interface{})
	PutAzureFunctionReceiver(value interface{})
	PutEmailReceiver(value interface{})
	PutEventHubReceiver(value interface{})
	PutItsmReceiver(value interface{})
	PutLogicAppReceiver(value interface{})
	PutSmsReceiver(value interface{})
	PutTimeouts(value *MonitorActionGroupTimeouts)
	PutVoiceReceiver(value interface{})
	PutWebhookReceiver(value interface{})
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
	ResetArmRoleReceiver()
	ResetAutomationRunbookReceiver()
	ResetAzureAppPushReceiver()
	ResetAzureFunctionReceiver()
	ResetEmailReceiver()
	ResetEnabled()
	ResetEventHubReceiver()
	ResetId()
	ResetItsmReceiver()
	ResetLocation()
	ResetLogicAppReceiver()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetSmsReceiver()
	ResetTags()
	ResetTimeouts()
	ResetVoiceReceiver()
	ResetWebhookReceiver()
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

// The jsii proxy struct for MonitorActionGroup
type jsiiProxy_MonitorActionGroup struct {
	internal.Type__cdktnTerraformResource
}

func (j *jsiiProxy_MonitorActionGroup) ArmRoleReceiver() MonitorActionGroupArmRoleReceiverList {
	var returns MonitorActionGroupArmRoleReceiverList
	_jsii_.Get(
		j,
		"armRoleReceiver",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) ArmRoleReceiverInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"armRoleReceiverInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) AutomationRunbookReceiver() MonitorActionGroupAutomationRunbookReceiverList {
	var returns MonitorActionGroupAutomationRunbookReceiverList
	_jsii_.Get(
		j,
		"automationRunbookReceiver",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) AutomationRunbookReceiverInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"automationRunbookReceiverInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) AzureAppPushReceiver() MonitorActionGroupAzureAppPushReceiverList {
	var returns MonitorActionGroupAzureAppPushReceiverList
	_jsii_.Get(
		j,
		"azureAppPushReceiver",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) AzureAppPushReceiverInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"azureAppPushReceiverInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) AzureFunctionReceiver() MonitorActionGroupAzureFunctionReceiverList {
	var returns MonitorActionGroupAzureFunctionReceiverList
	_jsii_.Get(
		j,
		"azureFunctionReceiver",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) AzureFunctionReceiverInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"azureFunctionReceiverInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Connection() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"connection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) EmailReceiver() MonitorActionGroupEmailReceiverList {
	var returns MonitorActionGroupEmailReceiverList
	_jsii_.Get(
		j,
		"emailReceiver",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) EmailReceiverInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"emailReceiverInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Enabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) EnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) EventHubReceiver() MonitorActionGroupEventHubReceiverList {
	var returns MonitorActionGroupEventHubReceiverList
	_jsii_.Get(
		j,
		"eventHubReceiver",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) EventHubReceiverInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"eventHubReceiverInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) IdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"idInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) ItsmReceiver() MonitorActionGroupItsmReceiverList {
	var returns MonitorActionGroupItsmReceiverList
	_jsii_.Get(
		j,
		"itsmReceiver",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) ItsmReceiverInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"itsmReceiverInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) LogicAppReceiver() MonitorActionGroupLogicAppReceiverList {
	var returns MonitorActionGroupLogicAppReceiverList
	_jsii_.Get(
		j,
		"logicAppReceiver",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) LogicAppReceiverInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"logicAppReceiverInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) NameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"nameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Provisioners() *[]interface{} {
	var returns *[]interface{}
	_jsii_.Get(
		j,
		"provisioners",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) ResourceGroupName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) ResourceGroupNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourceGroupNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) ShortName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"shortName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) ShortNameInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"shortNameInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) SmsReceiver() MonitorActionGroupSmsReceiverList {
	var returns MonitorActionGroupSmsReceiverList
	_jsii_.Get(
		j,
		"smsReceiver",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) SmsReceiverInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"smsReceiverInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Tags() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) TagsInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"tagsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) Timeouts() MonitorActionGroupTimeoutsOutputReference {
	var returns MonitorActionGroupTimeoutsOutputReference
	_jsii_.Get(
		j,
		"timeouts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) TimeoutsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"timeoutsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) VoiceReceiver() MonitorActionGroupVoiceReceiverList {
	var returns MonitorActionGroupVoiceReceiverList
	_jsii_.Get(
		j,
		"voiceReceiver",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) VoiceReceiverInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"voiceReceiverInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) WebhookReceiver() MonitorActionGroupWebhookReceiverList {
	var returns MonitorActionGroupWebhookReceiverList
	_jsii_.Get(
		j,
		"webhookReceiver",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MonitorActionGroup) WebhookReceiverInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"webhookReceiverInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group azurerm_monitor_action_group} Resource.
func NewMonitorActionGroup(scope constructs.Construct, id *string, config *MonitorActionGroupConfig) MonitorActionGroup {
	_init_.Initialize()

	if err := validateNewMonitorActionGroupParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_MonitorActionGroup{}

	_jsii_.Create(
		"@cdktn/provider-azurerm.monitorActionGroup.MonitorActionGroup",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/monitor_action_group azurerm_monitor_action_group} Resource.
func NewMonitorActionGroup_Override(m MonitorActionGroup, scope constructs.Construct, id *string, config *MonitorActionGroupConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-azurerm.monitorActionGroup.MonitorActionGroup",
		[]interface{}{scope, id, config},
		m,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetConnection(val interface{}) {
	if err := j.validateSetConnectionParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"connection",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetEnabled(val interface{}) {
	if err := j.validateSetEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"enabled",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetId(val *string) {
	if err := j.validateSetIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"id",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetProvisioners(val *[]interface{}) {
	if err := j.validateSetProvisionersParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"provisioners",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetResourceGroupName(val *string) {
	if err := j.validateSetResourceGroupNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"resourceGroupName",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetShortName(val *string) {
	if err := j.validateSetShortNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"shortName",
		val,
	)
}

func (j *jsiiProxy_MonitorActionGroup)SetTags(val *map[string]*string) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

// Generates CDKTN code for importing a MonitorActionGroup resource upon running "cdktn plan <stack-name>".
func MonitorActionGroup_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateMonitorActionGroup_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.monitorActionGroup.MonitorActionGroup",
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
func MonitorActionGroup_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateMonitorActionGroup_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.monitorActionGroup.MonitorActionGroup",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func MonitorActionGroup_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateMonitorActionGroup_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.monitorActionGroup.MonitorActionGroup",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func MonitorActionGroup_IsTerraformResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateMonitorActionGroup_IsTerraformResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-azurerm.monitorActionGroup.MonitorActionGroup",
		"isTerraformResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func MonitorActionGroup_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-azurerm.monitorActionGroup.MonitorActionGroup",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (m *jsiiProxy_MonitorActionGroup) AddDependsOn(dependency cdktn.ITerraformDependable) {
	if err := m.validateAddDependsOnParameters(dependency); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"addDependsOn",
		[]interface{}{dependency},
	)
}

func (m *jsiiProxy_MonitorActionGroup) AddMoveTarget(moveTarget *string) {
	if err := m.validateAddMoveTargetParameters(moveTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"addMoveTarget",
		[]interface{}{moveTarget},
	)
}

func (m *jsiiProxy_MonitorActionGroup) AddOverride(path *string, value interface{}) {
	if err := m.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (m *jsiiProxy_MonitorActionGroup) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (m *jsiiProxy_MonitorActionGroup) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (m *jsiiProxy_MonitorActionGroup) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (m *jsiiProxy_MonitorActionGroup) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (m *jsiiProxy_MonitorActionGroup) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (m *jsiiProxy_MonitorActionGroup) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (m *jsiiProxy_MonitorActionGroup) GetStringAttribute(terraformAttribute *string) *string {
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

func (m *jsiiProxy_MonitorActionGroup) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (m *jsiiProxy_MonitorActionGroup) HasResourceMove() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		m,
		"hasResourceMove",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorActionGroup) ImportFrom(id *string, provider cdktn.TerraformProvider) {
	if err := m.validateImportFromParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"importFrom",
		[]interface{}{id, provider},
	)
}

func (m *jsiiProxy_MonitorActionGroup) InstanceFqn(key interface{}) *string {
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

func (m *jsiiProxy_MonitorActionGroup) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (m *jsiiProxy_MonitorActionGroup) MarkWriteOnlyAttribute(value interface{}) interface{} {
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

func (m *jsiiProxy_MonitorActionGroup) MoveFromId(id *string) {
	if err := m.validateMoveFromIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"moveFromId",
		[]interface{}{id},
	)
}

func (m *jsiiProxy_MonitorActionGroup) MoveTo(moveTarget *string, index interface{}) {
	if err := m.validateMoveToParameters(moveTarget, index); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"moveTo",
		[]interface{}{moveTarget, index},
	)
}

func (m *jsiiProxy_MonitorActionGroup) MoveToId(id *string) {
	if err := m.validateMoveToIdParameters(id); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"moveToId",
		[]interface{}{id},
	)
}

func (m *jsiiProxy_MonitorActionGroup) OverrideLogicalId(newLogicalId *string) {
	if err := m.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutArmRoleReceiver(value interface{}) {
	if err := m.validatePutArmRoleReceiverParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putArmRoleReceiver",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutAutomationRunbookReceiver(value interface{}) {
	if err := m.validatePutAutomationRunbookReceiverParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putAutomationRunbookReceiver",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutAzureAppPushReceiver(value interface{}) {
	if err := m.validatePutAzureAppPushReceiverParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putAzureAppPushReceiver",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutAzureFunctionReceiver(value interface{}) {
	if err := m.validatePutAzureFunctionReceiverParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putAzureFunctionReceiver",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutEmailReceiver(value interface{}) {
	if err := m.validatePutEmailReceiverParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putEmailReceiver",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutEventHubReceiver(value interface{}) {
	if err := m.validatePutEventHubReceiverParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putEventHubReceiver",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutItsmReceiver(value interface{}) {
	if err := m.validatePutItsmReceiverParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putItsmReceiver",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutLogicAppReceiver(value interface{}) {
	if err := m.validatePutLogicAppReceiverParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putLogicAppReceiver",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutSmsReceiver(value interface{}) {
	if err := m.validatePutSmsReceiverParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putSmsReceiver",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutTimeouts(value *MonitorActionGroupTimeouts) {
	if err := m.validatePutTimeoutsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putTimeouts",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutVoiceReceiver(value interface{}) {
	if err := m.validatePutVoiceReceiverParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putVoiceReceiver",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) PutWebhookReceiver(value interface{}) {
	if err := m.validatePutWebhookReceiverParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"putWebhookReceiver",
		[]interface{}{value},
	)
}

func (m *jsiiProxy_MonitorActionGroup) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := m.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		m,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetArmRoleReceiver() {
	_jsii_.InvokeVoid(
		m,
		"resetArmRoleReceiver",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetAutomationRunbookReceiver() {
	_jsii_.InvokeVoid(
		m,
		"resetAutomationRunbookReceiver",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetAzureAppPushReceiver() {
	_jsii_.InvokeVoid(
		m,
		"resetAzureAppPushReceiver",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetAzureFunctionReceiver() {
	_jsii_.InvokeVoid(
		m,
		"resetAzureFunctionReceiver",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetEmailReceiver() {
	_jsii_.InvokeVoid(
		m,
		"resetEmailReceiver",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetEnabled() {
	_jsii_.InvokeVoid(
		m,
		"resetEnabled",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetEventHubReceiver() {
	_jsii_.InvokeVoid(
		m,
		"resetEventHubReceiver",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetId() {
	_jsii_.InvokeVoid(
		m,
		"resetId",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetItsmReceiver() {
	_jsii_.InvokeVoid(
		m,
		"resetItsmReceiver",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetLocation() {
	_jsii_.InvokeVoid(
		m,
		"resetLocation",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetLogicAppReceiver() {
	_jsii_.InvokeVoid(
		m,
		"resetLogicAppReceiver",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		m,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetSmsReceiver() {
	_jsii_.InvokeVoid(
		m,
		"resetSmsReceiver",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetTags() {
	_jsii_.InvokeVoid(
		m,
		"resetTags",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetTimeouts() {
	_jsii_.InvokeVoid(
		m,
		"resetTimeouts",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetVoiceReceiver() {
	_jsii_.InvokeVoid(
		m,
		"resetVoiceReceiver",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) ResetWebhookReceiver() {
	_jsii_.InvokeVoid(
		m,
		"resetWebhookReceiver",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MonitorActionGroup) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		m,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorActionGroup) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		m,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorActionGroup) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		m,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorActionGroup) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		m,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorActionGroup) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		m,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorActionGroup) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		m,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MonitorActionGroup) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

