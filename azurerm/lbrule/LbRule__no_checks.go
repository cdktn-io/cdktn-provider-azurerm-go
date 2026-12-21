// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package lbrule

// Building without runtime type checking enabled, so all the below just return nil

func (l *jsiiProxy_LbRule) validateAddDependsOnParameters(dependency cdktn.ITerraformDependable) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateAddMoveTargetParameters(moveTarget *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateAddOverrideParameters(path *string, value interface{}) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateGetAnyMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateGetBooleanAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateGetBooleanMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateGetListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateGetNumberAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateGetNumberListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateGetNumberMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateGetStringAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateGetStringMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateImportFromParameters(id *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateInstanceFqnParameters(key interface{}) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateInterpolationForAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateMarkWriteOnlyAttributeParameters(value interface{}) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateMoveFromIdParameters(id *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateMoveToParameters(moveTarget *string, index interface{}) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateMoveToIdParameters(id *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateOverrideLogicalIdParameters(newLogicalId *string) error {
	return nil
}

func (l *jsiiProxy_LbRule) validatePutTimeoutsParameters(value *LbRuleTimeouts) error {
	return nil
}

func (l *jsiiProxy_LbRule) validateRegisterProviderFeatureUsageParameters(feature cdktn.ProviderFeature) error {
	return nil
}

func validateLbRule_GenerateConfigForImportParameters(scope constructs.Construct, importToId *string, importFromId *string) error {
	return nil
}

func validateLbRule_IsConstructParameters(x interface{}) error {
	return nil
}

func validateLbRule_IsTerraformElementParameters(x interface{}) error {
	return nil
}

func validateLbRule_IsTerraformResourceParameters(x interface{}) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetBackendAddressPoolIdsParameters(val *[]*string) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetBackendPortParameters(val *float64) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetConnectionParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetCountParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetDisableOutboundSnatParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetFloatingIpEnabledParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetFrontendIpConfigurationNameParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetFrontendPortParameters(val *float64) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetIdParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetIdleTimeoutInMinutesParameters(val *float64) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetLifecycleParameters(val *cdktn.TerraformResourceLifecycle) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetLoadbalancerIdParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetLoadDistributionParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetNameParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetProbeIdParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetProtocolParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetProvisionersParameters(val *[]interface{}) error {
	return nil
}

func (j *jsiiProxy_LbRule) validateSetTcpResetEnabledParameters(val interface{}) error {
	return nil
}

func validateNewLbRuleParameters(scope constructs.Construct, id *string, config *LbRuleConfig) error {
	return nil
}

