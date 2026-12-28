package previewawslogsmixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// Output Format options for each destination of CfnLogGroupInsightsQueryLogs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as logs_mixins } from '@aws-cdk/mixins-preview/aws-logs';
//   const cfnLogGroupInsightsQueryLogsOutputFormat = new logs_mixins.CfnLogGroupInsightsQueryLogsOutputFormat();
//
// Experimental.
type CfnLogGroupInsightsQueryLogsOutputFormat interface {
}

// The jsii proxy struct for CfnLogGroupInsightsQueryLogsOutputFormat
type jsiiProxy_CfnLogGroupInsightsQueryLogsOutputFormat struct {
	_ byte // padding
}

// Experimental.
func NewCfnLogGroupInsightsQueryLogsOutputFormat() CfnLogGroupInsightsQueryLogsOutputFormat {
	_init_.Initialize()

	j := jsiiProxy_CfnLogGroupInsightsQueryLogsOutputFormat{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogsOutputFormat",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnLogGroupInsightsQueryLogsOutputFormat_Override(c CfnLogGroupInsightsQueryLogsOutputFormat) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_logs.mixins.CfnLogGroupInsightsQueryLogsOutputFormat",
		nil, // no parameters
		c,
	)
}

