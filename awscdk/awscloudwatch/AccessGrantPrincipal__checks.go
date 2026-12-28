//go:build !no_runtime_type_checking

package awscloudwatch

import (
	"fmt"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsiam"
)

func validateAccessGrantPrincipal_AccessProfileParameters(profile interfacesawscloudwatch.IAccessProfileRef) error {
	if profile == nil {
		return fmt.Errorf("parameter profile is required, but nil was provided")
	}

	return nil
}

func validateAccessGrantPrincipal_IamRoleParameters(role interfacesawsiam.IRoleRef) error {
	if role == nil {
		return fmt.Errorf("parameter role is required, but nil was provided")
	}

	return nil
}

func validateAccessGrantPrincipal_IamUserParameters(user interfacesawsiam.IUserRef) error {
	if user == nil {
		return fmt.Errorf("parameter user is required, but nil was provided")
	}

	return nil
}

func validateAccessGrantPrincipal_IdentityCenterGroupParameters(groupId *string) error {
	if groupId == nil {
		return fmt.Errorf("parameter groupId is required, but nil was provided")
	}

	return nil
}

func validateAccessGrantPrincipal_IdentityCenterUserParameters(options *IdentityCenterUserPrincipalOptions) error {
	if options == nil {
		return fmt.Errorf("parameter options is required, but nil was provided")
	}
	if err := _jsii_.ValidateStruct(options, func() string { return "parameter options" }); err != nil {
		return err
	}

	return nil
}

func validateAccessGrantPrincipal_OfParameters(principalType *string, principalId *string) error {
	if principalType == nil {
		return fmt.Errorf("parameter principalType is required, but nil was provided")
	}

	if principalId == nil {
		return fmt.Errorf("parameter principalId is required, but nil was provided")
	}

	return nil
}

