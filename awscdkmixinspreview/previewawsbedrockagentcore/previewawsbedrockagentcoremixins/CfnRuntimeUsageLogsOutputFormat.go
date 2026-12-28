package previewawsbedrockagentcoremixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// Output Format options for each destination of CfnRuntimeUsageLogs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnRuntimeUsageLogsOutputFormat = new bedrockagentcore_mixins.CfnRuntimeUsageLogsOutputFormat();
//
// Experimental.
type CfnRuntimeUsageLogsOutputFormat interface {
}

// The jsii proxy struct for CfnRuntimeUsageLogsOutputFormat
type jsiiProxy_CfnRuntimeUsageLogsOutputFormat struct {
	_ byte // padding
}

// Experimental.
func NewCfnRuntimeUsageLogsOutputFormat() CfnRuntimeUsageLogsOutputFormat {
	_init_.Initialize()

	j := jsiiProxy_CfnRuntimeUsageLogsOutputFormat{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrockagentcore.mixins.CfnRuntimeUsageLogsOutputFormat",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnRuntimeUsageLogsOutputFormat_Override(c CfnRuntimeUsageLogsOutputFormat) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrockagentcore.mixins.CfnRuntimeUsageLogsOutputFormat",
		nil, // no parameters
		c,
	)
}

