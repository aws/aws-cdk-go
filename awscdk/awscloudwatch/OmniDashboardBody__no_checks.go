//go:build no_runtime_type_checking

package awscloudwatch

// Building without runtime type checking enabled, so all the below just return nil

func (o *jsiiProxy_OmniDashboardBody) validateBindParameters(scope constructs.Construct) error {
	return nil
}

func validateOmniDashboardBody_FromFileParameters(filePath *string) error {
	return nil
}

func validateOmniDashboardBody_FromObjectParameters(body *map[string]interface{}) error {
	return nil
}

func validateOmniDashboardBody_FromStringParameters(json *string) error {
	return nil
}

