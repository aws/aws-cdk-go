//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (a *jsiiProxy_AccessProfile) validateAddAccessGrantParameters(id *string, options *AccessProfileGrantOptions) error {
	return nil
}

func (a *jsiiProxy_AccessProfile) validateApplyCrossStackReferenceStrengthParameters(strength awscdk.ReferenceStrength) error {
	return nil
}

func (a *jsiiProxy_AccessProfile) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

func (a *jsiiProxy_AccessProfile) validateGetResourceArnAttributeParameters(arnAttr *string, arnComponents *awscdk.ArnComponents) error {
	return nil
}

func (a *jsiiProxy_AccessProfile) validateGetResourceNameAttributeParameters(nameAttr *string) error {
	return nil
}

func validateAccessProfile_FromAccessProfileAttributesParameters(scope constructs.Construct, id *string, attrs *AccessProfileAttributes) error {
	return nil
}

func validateAccessProfile_IsConstructParameters(x interface{}) error {
	return nil
}

func validateAccessProfile_IsOwnedResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateAccessProfile_IsResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateNewAccessProfileParameters(scope constructs.Construct, id *string, props *AccessProfileProps) error {
	return nil
}

