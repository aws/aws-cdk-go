//go:build !no_runtime_type_checking

package awscloudwatch

import (
	"fmt"

	"github.com/aws/constructs-go/constructs/v10"
)

func (o *jsiiProxy_OmniDashboardBody) validateBindParameters(scope constructs.Construct) error {
	if scope == nil {
		return fmt.Errorf("parameter scope is required, but nil was provided")
	}

	return nil
}

func validateOmniDashboardBody_FromFileParameters(filePath *string) error {
	if filePath == nil {
		return fmt.Errorf("parameter filePath is required, but nil was provided")
	}

	return nil
}

func validateOmniDashboardBody_FromObjectParameters(body *map[string]interface{}) error {
	if body == nil {
		return fmt.Errorf("parameter body is required, but nil was provided")
	}

	return nil
}

func validateOmniDashboardBody_FromStringParameters(json *string) error {
	if json == nil {
		return fmt.Errorf("parameter json is required, but nil was provided")
	}

	return nil
}

