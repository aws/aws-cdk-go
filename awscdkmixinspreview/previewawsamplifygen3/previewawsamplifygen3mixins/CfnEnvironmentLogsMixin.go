package previewawsamplifygen3mixins

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/previewawsamplifygen3/previewawsamplifygen3mixins/internal"
	"github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/previewawslogs"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::AmplifyGen3::Environment, a custom environment of an AWS Amplify Gen 3 app.
//
// The production and preview environments that every app has are configured on AWS::AmplifyGen3::App.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_logs as logs } from '@aws-cdk/mixins-preview';
//   import { mixins as amplifygen3_mixins } from '@aws-cdk/mixins-preview/aws-amplifygen3';
//
//   declare const logsDelivery: logs.ILogsDelivery;
//   const cfnEnvironmentLogsMixin = new amplifygen3_mixins.CfnEnvironmentLogsMixin('logType', logsDelivery);
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html
//
type CfnEnvironmentLogsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	LogDelivery() previewawslogs.ILogsDelivery
	LogType() *string
	// Apply vended logs configuration to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnEnvironmentLogsMixin
type jsiiProxy_CfnEnvironmentLogsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnEnvironmentLogsMixin) LogDelivery() previewawslogs.ILogsDelivery {
	var returns previewawslogs.ILogsDelivery
	_jsii_.Get(
		j,
		"logDelivery",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnEnvironmentLogsMixin) LogType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logType",
		&returns,
	)
	return returns
}


// Create a mixin to enable vended logs for `AWS::AmplifyGen3::Environment`.
func NewCfnEnvironmentLogsMixin(logType *string, logDelivery previewawslogs.ILogsDelivery) CfnEnvironmentLogsMixin {
	_init_.Initialize()

	if err := validateNewCfnEnvironmentLogsMixinParameters(logType, logDelivery); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnEnvironmentLogsMixin{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentLogsMixin",
		[]interface{}{logType, logDelivery},
		&j,
	)

	return &j
}

// Create a mixin to enable vended logs for `AWS::AmplifyGen3::Environment`.
func NewCfnEnvironmentLogsMixin_Override(c CfnEnvironmentLogsMixin, logType *string, logDelivery previewawslogs.ILogsDelivery) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentLogsMixin",
		[]interface{}{logType, logDelivery},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnEnvironmentLogsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnEnvironmentLogsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentLogsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnEnvironmentLogsMixin_BACKEND_ACCESS_LOGS() CfnEnvironmentBackendAccessLogs {
	_init_.Initialize()
	var returns CfnEnvironmentBackendAccessLogs
	_jsii_.StaticGet(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentLogsMixin",
		"BACKEND_ACCESS_LOGS",
		&returns,
	)
	return returns
}

func CfnEnvironmentLogsMixin_DATABASE_LOGS() CfnEnvironmentDatabaseLogs {
	_init_.Initialize()
	var returns CfnEnvironmentDatabaseLogs
	_jsii_.StaticGet(
		"@aws-cdk/mixins-preview.aws_amplifygen3.mixins.CfnEnvironmentLogsMixin",
		"DATABASE_LOGS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnEnvironmentLogsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnEnvironmentLogsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

