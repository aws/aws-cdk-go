//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func validateDomainIdentifier_FromDomainParameters(domain interfacesawscloudwatch.IDomainRef) error {
	return nil
}

func validateDomainIdentifier_FromDomainForOrganizationParameters(domain interfacesawscloudwatch.IDomainForOrganizationRef) error {
	return nil
}

func validateDomainIdentifier_FromDomainIdParameters(domainId *string) error {
	return nil
}

