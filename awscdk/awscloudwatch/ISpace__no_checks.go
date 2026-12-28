//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (i *jsiiProxy_ISpace) validateAddAccessGrantParameters(id *string, options *AccessGrantOptions) error {
	return nil
}

func (i *jsiiProxy_ISpace) validateAddOmniDashboardParameters(id *string, options *OmniDashboardOptions) error {
	return nil
}

func (i *jsiiProxy_ISpace) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

