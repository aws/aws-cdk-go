//go:build !no_runtime_type_checking

package awscloudwatch

import (
	"fmt"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawssso"
)

func validateIdentityCenterInstance_FromInstanceParameters(instance interfacesawssso.IInstanceRef) error {
	if instance == nil {
		return fmt.Errorf("parameter instance is required, but nil was provided")
	}

	return nil
}

func validateIdentityCenterInstance_FromInstanceArnParameters(instanceArn *string) error {
	if instanceArn == nil {
		return fmt.Errorf("parameter instanceArn is required, but nil was provided")
	}

	return nil
}

