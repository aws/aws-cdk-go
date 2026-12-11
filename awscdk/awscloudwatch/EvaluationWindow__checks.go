//go:build !no_runtime_type_checking

package awscloudwatch

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func validateEvaluationWindow_WallClockWindowParameters(options *WallClockWindowOptions) error {
	if err := _jsii_.ValidateStruct(options, func() string { return "parameter options" }); err != nil {
		return err
	}

	return nil
}

