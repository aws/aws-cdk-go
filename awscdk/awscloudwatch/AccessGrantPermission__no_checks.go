//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (a *jsiiProxy_AccessGrantPermission) validateWithActionScopesParameters(scopedActions *[]*ScopedAction) error {
	return nil
}

func validateAccessGrantPermission_AssumeAccessProfileParameters(profile interfacesawscloudwatch.IAccessProfileRef) error {
	return nil
}

func validateAccessGrantPermission_CustomParameters(scopedActions *[]*ScopedAction) error {
	return nil
}

