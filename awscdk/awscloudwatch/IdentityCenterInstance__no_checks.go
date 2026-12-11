//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func validateIdentityCenterInstance_FromInstanceParameters(instance interfacesawssso.IInstanceRef) error {
	return nil
}

func validateIdentityCenterInstance_FromInstanceArnParameters(instanceArn *string) error {
	return nil
}

