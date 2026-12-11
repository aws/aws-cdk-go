//go:build !no_runtime_type_checking

package awscloudwatch

import (
	"fmt"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
)

func validateDomainIdentifier_FromDomainParameters(domain interfacesawscloudwatch.IDomainRef) error {
	if domain == nil {
		return fmt.Errorf("parameter domain is required, but nil was provided")
	}

	return nil
}

func validateDomainIdentifier_FromDomainForOrganizationParameters(domain interfacesawscloudwatch.IDomainForOrganizationRef) error {
	if domain == nil {
		return fmt.Errorf("parameter domain is required, but nil was provided")
	}

	return nil
}

func validateDomainIdentifier_FromDomainIdParameters(domainId *string) error {
	if domainId == nil {
		return fmt.Errorf("parameter domainId is required, but nil was provided")
	}

	return nil
}

