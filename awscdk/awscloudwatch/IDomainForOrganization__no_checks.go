//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (i *jsiiProxy_IDomainForOrganization) validateAddAccessGrantParameters(id *string, options *DomainAccessGrantForOrganizationOptions) error {
	return nil
}

func (i *jsiiProxy_IDomainForOrganization) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

