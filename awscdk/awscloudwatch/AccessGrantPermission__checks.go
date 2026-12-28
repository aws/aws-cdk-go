//go:build !no_runtime_type_checking

package awscloudwatch

import (
	"fmt"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
)

func (a *jsiiProxy_AccessGrantPermission) validateWithActionScopesParameters(scopedActions *[]*ScopedAction) error {
	if scopedActions == nil {
		return fmt.Errorf("parameter scopedActions is required, but nil was provided")
	}
	for idx_bcfe91, v := range *scopedActions {
		if err := _jsii_.ValidateStruct(v, func() string { return fmt.Sprintf("parameter scopedActions[%#v]", idx_bcfe91) }); err != nil {
			return err
		}
	}

	return nil
}

func validateAccessGrantPermission_AssumeAccessProfileParameters(profile interfacesawscloudwatch.IAccessProfileRef) error {
	if profile == nil {
		return fmt.Errorf("parameter profile is required, but nil was provided")
	}

	return nil
}

func validateAccessGrantPermission_CustomParameters(scopedActions *[]*ScopedAction) error {
	if scopedActions == nil {
		return fmt.Errorf("parameter scopedActions is required, but nil was provided")
	}
	for idx_bcfe91, v := range *scopedActions {
		if err := _jsii_.ValidateStruct(v, func() string { return fmt.Sprintf("parameter scopedActions[%#v]", idx_bcfe91) }); err != nil {
			return err
		}
	}

	return nil
}

