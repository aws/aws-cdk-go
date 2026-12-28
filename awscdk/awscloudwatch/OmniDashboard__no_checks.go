//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (o *jsiiProxy_OmniDashboard) validateApplyCrossStackReferenceStrengthParameters(strength awscdk.ReferenceStrength) error {
	return nil
}

func (o *jsiiProxy_OmniDashboard) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

func (o *jsiiProxy_OmniDashboard) validateGetResourceArnAttributeParameters(arnAttr *string, arnComponents *awscdk.ArnComponents) error {
	return nil
}

func (o *jsiiProxy_OmniDashboard) validateGetResourceNameAttributeParameters(nameAttr *string) error {
	return nil
}

func validateOmniDashboard_FromOmniDashboardArnParameters(scope constructs.Construct, id *string, omniDashboardArn *string) error {
	return nil
}

func validateOmniDashboard_FromOmniDashboardAttributesParameters(scope constructs.Construct, id *string, attrs *OmniDashboardAttributes) error {
	return nil
}

func validateOmniDashboard_IsConstructParameters(x interface{}) error {
	return nil
}

func validateOmniDashboard_IsOwnedResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateOmniDashboard_IsResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateNewOmniDashboardParameters(scope constructs.Construct, id *string, props *OmniDashboardProps) error {
	return nil
}

