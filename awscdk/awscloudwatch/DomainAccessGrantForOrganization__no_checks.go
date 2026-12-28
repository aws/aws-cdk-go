//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (d *jsiiProxy_DomainAccessGrantForOrganization) validateApplyCrossStackReferenceStrengthParameters(strength awscdk.ReferenceStrength) error {
	return nil
}

func (d *jsiiProxy_DomainAccessGrantForOrganization) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

func (d *jsiiProxy_DomainAccessGrantForOrganization) validateGetResourceArnAttributeParameters(arnAttr *string, arnComponents *awscdk.ArnComponents) error {
	return nil
}

func (d *jsiiProxy_DomainAccessGrantForOrganization) validateGetResourceNameAttributeParameters(nameAttr *string) error {
	return nil
}

func validateDomainAccessGrantForOrganization_FromDomainAccessGrantForOrganizationArnParameters(scope constructs.Construct, id *string, domainAccessGrantForOrganizationArn *string) error {
	return nil
}

func validateDomainAccessGrantForOrganization_IsConstructParameters(x interface{}) error {
	return nil
}

func validateDomainAccessGrantForOrganization_IsOwnedResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateDomainAccessGrantForOrganization_IsResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateNewDomainAccessGrantForOrganizationParameters(scope constructs.Construct, id *string, props *DomainAccessGrantForOrganizationProps) error {
	return nil
}

