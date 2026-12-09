// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package machinelearningregistry

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-azurerm-go/azurerm/v19/machinelearningregistry/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MachineLearningRegistryReplicationRegionOutputReference interface {
	cdktn.ComplexObject
	// the index of the complex object in a list.
	// Experimental.
	ComplexObjectIndex() interface{}
	// Experimental.
	SetComplexObjectIndex(val interface{})
	// set to true if this item is from inside a set and needs tolist() for accessing it set to "0" for single list items.
	// Experimental.
	ComplexObjectIsFromSet() *bool
	// Experimental.
	SetComplexObjectIsFromSet(val *bool)
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	Location() *string
	SetLocation(val *string)
	LocationInput() *string
	SystemCreatedContainerRegistryId() *string
	SystemCreatedContainerRegistryName() *string
	SystemCreatedStorageAccountHierarchicalNamespaceEnabled() interface{}
	SetSystemCreatedStorageAccountHierarchicalNamespaceEnabled(val interface{})
	SystemCreatedStorageAccountHierarchicalNamespaceEnabledInput() interface{}
	SystemCreatedStorageAccountId() *string
	SystemCreatedStorageAccountName() *string
	SystemCreatedStorageAccountType() *string
	SetSystemCreatedStorageAccountType(val *string)
	SystemCreatedStorageAccountTypeInput() *string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	// Experimental.
	ComputeFqn() *string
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
	InterpolationAsList() cdktn.IResolvable
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	ResetSystemCreatedStorageAccountHierarchicalNamespaceEnabled()
	ResetSystemCreatedStorageAccountType()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for MachineLearningRegistryReplicationRegionOutputReference
type jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) Location() *string {
	var returns *string
	_jsii_.Get(
		j,
		"location",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) LocationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"locationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) SystemCreatedContainerRegistryId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"systemCreatedContainerRegistryId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) SystemCreatedContainerRegistryName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"systemCreatedContainerRegistryName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) SystemCreatedStorageAccountHierarchicalNamespaceEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"systemCreatedStorageAccountHierarchicalNamespaceEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) SystemCreatedStorageAccountHierarchicalNamespaceEnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"systemCreatedStorageAccountHierarchicalNamespaceEnabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) SystemCreatedStorageAccountId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"systemCreatedStorageAccountId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) SystemCreatedStorageAccountName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"systemCreatedStorageAccountName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) SystemCreatedStorageAccountType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"systemCreatedStorageAccountType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) SystemCreatedStorageAccountTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"systemCreatedStorageAccountTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewMachineLearningRegistryReplicationRegionOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) MachineLearningRegistryReplicationRegionOutputReference {
	_init_.Initialize()

	if err := validateNewMachineLearningRegistryReplicationRegionOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-azurerm.machineLearningRegistry.MachineLearningRegistryReplicationRegionOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewMachineLearningRegistryReplicationRegionOutputReference_Override(m MachineLearningRegistryReplicationRegionOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-azurerm.machineLearningRegistry.MachineLearningRegistryReplicationRegionOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		m,
	)
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference)SetLocation(val *string) {
	if err := j.validateSetLocationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"location",
		val,
	)
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference)SetSystemCreatedStorageAccountHierarchicalNamespaceEnabled(val interface{}) {
	if err := j.validateSetSystemCreatedStorageAccountHierarchicalNamespaceEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"systemCreatedStorageAccountHierarchicalNamespaceEnabled",
		val,
	)
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference)SetSystemCreatedStorageAccountType(val *string) {
	if err := j.validateSetSystemCreatedStorageAccountTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"systemCreatedStorageAccountType",
		val,
	)
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		m,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		m,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) ResetSystemCreatedStorageAccountHierarchicalNamespaceEnabled() {
	_jsii_.InvokeVoid(
		m,
		"resetSystemCreatedStorageAccountHierarchicalNamespaceEnabled",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) ResetSystemCreatedStorageAccountType() {
	_jsii_.InvokeVoid(
		m,
		"resetSystemCreatedStorageAccountType",
		nil, // no parameters
	)
}

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := m.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		m,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (m *jsiiProxy_MachineLearningRegistryReplicationRegionOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		m,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

