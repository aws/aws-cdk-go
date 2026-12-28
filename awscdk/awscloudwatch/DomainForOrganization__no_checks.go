//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (d *jsiiProxy_DomainForOrganization) validateAddAccessGrantParameters(id *string, options *DomainAccessGrantForOrganizationOptions) error {
	return nil
}

func (d *jsiiProxy_DomainForOrganization) validateApplyCrossStackReferenceStrengthParameters(strength awscdk.ReferenceStrength) error {
	return nil
}

func (d *jsiiProxy_DomainForOrganization) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

func (d *jsiiProxy_DomainForOrganization) validateGetResourceArnAttributeParameters(arnAttr *string, arnComponents *awscdk.ArnComponents) error {
	return nil
}

func (d *jsiiProxy_DomainForOrganization) validateGetResourceNameAttributeParameters(nameAttr *string) error {
	return nil
}

func validateDomainForOrganization_FromDomainForOrganizationArnParameters(scope constructs.Construct, id *string, domainForOrganizationArn *string) error {
	return nil
}

func validateDomainForOrganization_FromDomainForOrganizationIdParameters(scope constructs.Construct, id *string, domainForOrganizationId *string) error {
	return nil
}

func validateDomainForOrganization_IsConstructParameters(x interface{}) error {
	return nil
}

func validateDomainForOrganization_IsOwnedResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateDomainForOrganization_IsResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateNewDomainForOrganizationParameters(scope constructs.Construct, id *string, props *DomainForOrganizationProps) error {
	return nil
}

