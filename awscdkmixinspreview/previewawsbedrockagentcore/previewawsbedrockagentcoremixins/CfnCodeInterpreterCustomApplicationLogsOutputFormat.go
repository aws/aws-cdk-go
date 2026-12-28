package previewawsbedrockagentcoremixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// Output Format options for each destination of CfnCodeInterpreterCustomApplicationLogs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as bedrockagentcore_mixins } from '@aws-cdk/mixins-preview/aws-bedrockagentcore';
//   const cfnCodeInterpreterCustomApplicationLogsOutputFormat = new bedrockagentcore_mixins.CfnCodeInterpreterCustomApplicationLogsOutputFormat();
//
// Experimental.
type CfnCodeInterpreterCustomApplicationLogsOutputFormat interface {
}

// The jsii proxy struct for CfnCodeInterpreterCustomApplicationLogsOutputFormat
type jsiiProxy_CfnCodeInterpreterCustomApplicationLogsOutputFormat struct {
	_ byte // padding
}

// Experimental.
func NewCfnCodeInterpreterCustomApplicationLogsOutputFormat() CfnCodeInterpreterCustomApplicationLogsOutputFormat {
	_init_.Initialize()

	j := jsiiProxy_CfnCodeInterpreterCustomApplicationLogsOutputFormat{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrockagentcore.mixins.CfnCodeInterpreterCustomApplicationLogsOutputFormat",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnCodeInterpreterCustomApplicationLogsOutputFormat_Override(c CfnCodeInterpreterCustomApplicationLogsOutputFormat) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_bedrockagentcore.mixins.CfnCodeInterpreterCustomApplicationLogsOutputFormat",
		nil, // no parameters
		c,
	)
}

