//go:build no_runtime_type_checking

package awsobservabilityadmin

// Building without runtime type checking enabled, so all the below just return nil

func (i *jsiiProxy_IDatasetIntegration) validateAddToRolePolicyParameters(statement awsiam.PolicyStatement) error {
	return nil
}

func (i *jsiiProxy_IDatasetIntegration) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

