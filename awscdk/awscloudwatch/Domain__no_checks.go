//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (d *jsiiProxy_Domain) validateApplyCrossStackReferenceStrengthParameters(strength awscdk.ReferenceStrength) error {
	return nil
}

func (d *jsiiProxy_Domain) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

func (d *jsiiProxy_Domain) validateGetResourceArnAttributeParameters(arnAttr *string, arnComponents *awscdk.ArnComponents) error {
	return nil
}

func (d *jsiiProxy_Domain) validateGetResourceNameAttributeParameters(nameAttr *string) error {
	return nil
}

func validateDomain_FromDomainArnParameters(scope constructs.Construct, id *string, domainArn *string) error {
	return nil
}

func validateDomain_FromDomainIdParameters(scope constructs.Construct, id *string, domainId *string) error {
	return nil
}

func validateDomain_IsConstructParameters(x interface{}) error {
	return nil
}

func validateDomain_IsOwnedResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateDomain_IsResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateNewDomainParameters(scope constructs.Construct, id *string, props *DomainProps) error {
	return nil
}

