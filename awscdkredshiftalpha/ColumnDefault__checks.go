//go:build !no_runtime_type_checking

package awscdkredshiftalpha

import (
	"fmt"
)

func validateColumnDefault_IsColumnDefaultParameters(x interface{}) error {
	if x == nil {
		return fmt.Errorf("parameter x is required, but nil was provided")
	}

	return nil
}

func validateColumnDefault_LiteralParameters(value *string) error {
	if value == nil {
		return fmt.Errorf("parameter value is required, but nil was provided")
	}

	return nil
}

func validateColumnDefault_UnquotedParameters(value *string) error {
	if value == nil {
		return fmt.Errorf("parameter value is required, but nil was provided")
	}

	return nil
}

