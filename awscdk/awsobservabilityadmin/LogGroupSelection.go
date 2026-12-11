package awsobservabilityadmin

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawslogs"
)

// A set of log groups, for the `logGroups` and `excludeLogGroups` props of a dataset integration.
//
// A selection only shapes the identity policy of the integration's execution role: the
// integration forwards the log groups that the role may call `logs:IntegrateWithDataset` on.
//
// Example:
//   var appLogGroup ILogGroupRef
//   var auditLogGroup ILogGroupRef
//
//
//   observabilityadmin.NewDatasetIntegration(this, jsii.String("DatasetIntegration"), &DatasetIntegrationProps{
//   	LogGroups: observabilityadmin.LogGroupSelection_FromLogGroups([]ILogGroupRef{
//   		appLogGroup,
//   		auditLogGroup,
//   	}),
//   })
//
type LogGroupSelection interface {
}

// The jsii proxy struct for LogGroupSelection
type jsiiProxy_LogGroupSelection struct {
	_ byte // padding
}

// Every log group in the account and Region of the dataset integration's stack.
func LogGroupSelection_All() LogGroupSelection {
	_init_.Initialize()

	var returns LogGroupSelection

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_observabilityadmin.LogGroupSelection",
		"all",
		nil, // no parameters
		&returns,
	)

	return returns
}

// These log groups.
//
// They must be in the account and Region of the dataset integration's stack.
func LogGroupSelection_FromLogGroups(logGroups *[]interfacesawslogs.ILogGroupRef) LogGroupSelection {
	_init_.Initialize()

	if err := validateLogGroupSelection_FromLogGroupsParameters(logGroups); err != nil {
		panic(err)
	}
	var returns LogGroupSelection

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_observabilityadmin.LogGroupSelection",
		"fromLogGroups",
		[]interface{}{logGroups},
		&returns,
	)

	return returns
}

// Log groups whose names start with one of these prefixes.
func LogGroupSelection_FromNamePrefixes(prefixes *[]*string) LogGroupSelection {
	_init_.Initialize()

	if err := validateLogGroupSelection_FromNamePrefixesParameters(prefixes); err != nil {
		panic(err)
	}
	var returns LogGroupSelection

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_observabilityadmin.LogGroupSelection",
		"fromNamePrefixes",
		[]interface{}{prefixes},
		&returns,
	)

	return returns
}

