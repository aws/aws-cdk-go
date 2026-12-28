//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func validateDomainAccessGrantForOrganizationPrincipal_IamRoleParameters(role interfacesawsiam.IRoleRef) error {
	return nil
}

func validateDomainAccessGrantForOrganizationPrincipal_IamUserParameters(user interfacesawsiam.IUserRef) error {
	return nil
}

func validateDomainAccessGrantForOrganizationPrincipal_IdentityCenterGroupParameters(groupId *string) error {
	return nil
}

func validateDomainAccessGrantForOrganizationPrincipal_IdentityCenterUserParameters(options *IdentityCenterUserPrincipalOptions) error {
	return nil
}

func validateDomainAccessGrantForOrganizationPrincipal_OfParameters(principalType *string, principalId *string) error {
	return nil
}

