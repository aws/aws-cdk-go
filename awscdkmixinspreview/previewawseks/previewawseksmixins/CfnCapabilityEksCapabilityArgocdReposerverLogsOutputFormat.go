package previewawseksmixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// Output Format options for each destination of CfnCapabilityEksCapabilityArgocdReposerverLogs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat = new eks_mixins.CfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat();
//
// Experimental.
type CfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat interface {
}

// The jsii proxy struct for CfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat
type jsiiProxy_CfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat struct {
	_ byte // padding
}

// Experimental.
func NewCfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat() CfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat {
	_init_.Initialize()

	j := jsiiProxy_CfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_eks.mixins.CfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewCfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat_Override(c CfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_eks.mixins.CfnCapabilityEksCapabilityArgocdReposerverLogsOutputFormat",
		nil, // no parameters
		c,
	)
}

