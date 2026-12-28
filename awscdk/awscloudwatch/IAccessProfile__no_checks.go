//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (i *jsiiProxy_IAccessProfile) validateAddAccessGrantParameters(id *string, options *AccessProfileGrantOptions) error {
	return nil
}

func (i *jsiiProxy_IAccessProfile) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

