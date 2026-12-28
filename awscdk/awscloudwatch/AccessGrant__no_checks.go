//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (a *jsiiProxy_AccessGrant) validateApplyCrossStackReferenceStrengthParameters(strength awscdk.ReferenceStrength) error {
	return nil
}

func (a *jsiiProxy_AccessGrant) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

func (a *jsiiProxy_AccessGrant) validateGetResourceArnAttributeParameters(arnAttr *string, arnComponents *awscdk.ArnComponents) error {
	return nil
}

func (a *jsiiProxy_AccessGrant) validateGetResourceNameAttributeParameters(nameAttr *string) error {
	return nil
}

func validateAccessGrant_FromAccessGrantArnParameters(scope constructs.Construct, id *string, accessGrantArn *string) error {
	return nil
}

func validateAccessGrant_IsConstructParameters(x interface{}) error {
	return nil
}

func validateAccessGrant_IsOwnedResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateAccessGrant_IsResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateNewAccessGrantParameters(scope constructs.Construct, id *string, props *AccessGrantProps) error {
	return nil
}

