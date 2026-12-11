//go:build !no_runtime_type_checking

package awsobservabilityadmin

import (
	"fmt"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
)

func validateLogGroupSelection_FromLogGroupsParameters(logGroups *[]interfacesawslogs.ILogGroupRef) error {
	if logGroups == nil {
		return fmt.Errorf("parameter logGroups is required, but nil was provided")
	}

	return nil
}

func validateLogGroupSelection_FromNamePrefixesParameters(prefixes *[]*string) error {
	if prefixes == nil {
		return fmt.Errorf("parameter prefixes is required, but nil was provided")
	}

	return nil
}

