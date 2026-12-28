package previewawsamplifygen3mixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// Output Format options for each destination of CfnEnvironmentBackendAccessLogs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as amplifygen3_mixins } from '@aws-cdk/mixins-preview/aws-amplifygen3';
//   const cfnEnvironmentBackendAccessLogsOutputFormat = new amplifygen3_mixins.CfnEnvironmentBackendAccessLogsOutputFormat();
//
// Experimental.
type CfnEnvironmentBackendAccessLogsOutputFormat interface {
}

// The jsii proxy struct for CfnEnvironmentBackendAccessLogsOutputFormat
type jsiiProxy_CfnEnvironmentBackendAccessLogsOutputFormat struct {
	_ byte // padding
}

// Experimental.
func NewCfnEnvironmentBackendAccessLogsOutputFormat() CfnEnvironmentBackendAccessLogsOutputFormat {
	_init_.Initialize()

	j := jsiiProxy_CfnEnvironmentBackendAccessLogsOutputFormat{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogsOutputFormat",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnEnvironmentBackendAccessLogsOutputFormat_Override(c CfnEnvironmentBackendAccessLogsOutputFormat) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentBackendAccessLogsOutputFormat",
		nil, // no parameters
		c,
	)
}

