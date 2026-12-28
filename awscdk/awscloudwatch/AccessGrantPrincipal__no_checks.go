//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func validateAccessGrantPrincipal_AccessProfileParameters(profile interfacesawscloudwatch.IAccessProfileRef) error {
	return nil
}

func validateAccessGrantPrincipal_IamRoleParameters(role interfacesawsiam.IRoleRef) error {
	return nil
}

func validateAccessGrantPrincipal_IamUserParameters(user interfacesawsiam.IUserRef) error {
	return nil
}

func validateAccessGrantPrincipal_IdentityCenterGroupParameters(groupId *string) error {
	return nil
}

func validateAccessGrantPrincipal_IdentityCenterUserParameters(options *IdentityCenterUserPrincipalOptions) error {
	return nil
}

func validateAccessGrantPrincipal_OfParameters(principalType *string, principalId *string) error {
	return nil
}

