//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (s *jsiiProxy_Space) validateAddAccessGrantParameters(id *string, options *AccessGrantOptions) error {
	return nil
}

func (s *jsiiProxy_Space) validateAddOmniDashboardParameters(id *string, options *OmniDashboardOptions) error {
	return nil
}

func (s *jsiiProxy_Space) validateApplyCrossStackReferenceStrengthParameters(strength awscdk.ReferenceStrength) error {
	return nil
}

func (s *jsiiProxy_Space) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

func (s *jsiiProxy_Space) validateGetResourceArnAttributeParameters(arnAttr *string, arnComponents *awscdk.ArnComponents) error {
	return nil
}

func (s *jsiiProxy_Space) validateGetResourceNameAttributeParameters(nameAttr *string) error {
	return nil
}

func validateSpace_FromSpaceArnParameters(scope constructs.Construct, id *string, spaceArn *string) error {
	return nil
}

func validateSpace_FromSpaceAttributesParameters(scope constructs.Construct, id *string, attrs *SpaceAttributes) error {
	return nil
}

func validateSpace_IsConstructParameters(x interface{}) error {
	return nil
}

func validateSpace_IsOwnedResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateSpace_IsResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateNewSpaceParameters(scope constructs.Construct, id *string, props *SpaceProps) error {
	return nil
}

