//go:build no_runtime_type_checking

package awsobservabilityadmin

// Building without runtime type checking enabled, so all the below just return nil

func validateLogGroupSelection_FromLogGroupsParameters(logGroups *[]interfacesawslogs.ILogGroupRef) error {
	return nil
}

func validateLogGroupSelection_FromNamePrefixesParameters(prefixes *[]*string) error {
	return nil
}

