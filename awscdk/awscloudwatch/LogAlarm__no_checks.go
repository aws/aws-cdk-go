//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (l *jsiiProxy_LogAlarm) validateAddAlarmMuteRuleParameters(id *string, options *AlarmMuteRuleOptions) error {
	return nil
}

func (l *jsiiProxy_LogAlarm) validateApplyCrossStackReferenceStrengthParameters(strength awscdk.ReferenceStrength) error {
	return nil
}

func (l *jsiiProxy_LogAlarm) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

func (l *jsiiProxy_LogAlarm) validateGetResourceArnAttributeParameters(arnAttr *string, arnComponents *awscdk.ArnComponents) error {
	return nil
}

func (l *jsiiProxy_LogAlarm) validateGetResourceNameAttributeParameters(nameAttr *string) error {
	return nil
}

func validateLogAlarm_FromLogAlarmArnParameters(scope constructs.Construct, id *string, logAlarmArn *string) error {
	return nil
}

func validateLogAlarm_FromLogAlarmNameParameters(scope constructs.Construct, id *string, logAlarmName *string) error {
	return nil
}

func validateLogAlarm_IsConstructParameters(x interface{}) error {
	return nil
}

func validateLogAlarm_IsOwnedResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateLogAlarm_IsResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateNewLogAlarmParameters(scope constructs.Construct, id *string, props *LogAlarmProps) error {
	return nil
}

