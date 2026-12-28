package previewawsamplifygen3mixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// Output Format options for each destination of CfnEnvironmentDatabaseLogs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as amplifygen3_mixins } from '@aws-cdk/mixins-preview/aws-amplifygen3';
//   const cfnEnvironmentDatabaseLogsOutputFormat = new amplifygen3_mixins.CfnEnvironmentDatabaseLogsOutputFormat();
//
// Experimental.
type CfnEnvironmentDatabaseLogsOutputFormat interface {
}

// The jsii proxy struct for CfnEnvironmentDatabaseLogsOutputFormat
type jsiiProxy_CfnEnvironmentDatabaseLogsOutputFormat struct {
	_ byte // padding
}

// Experimental.
func NewCfnEnvironmentDatabaseLogsOutputFormat() CfnEnvironmentDatabaseLogsOutputFormat {
	_init_.Initialize()

	j := jsiiProxy_CfnEnvironmentDatabaseLogsOutputFormat{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogsOutputFormat",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnEnvironmentDatabaseLogsOutputFormat_Override(c CfnEnvironmentDatabaseLogsOutputFormat) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentDatabaseLogsOutputFormat",
		nil, // no parameters
		c,
	)
}

