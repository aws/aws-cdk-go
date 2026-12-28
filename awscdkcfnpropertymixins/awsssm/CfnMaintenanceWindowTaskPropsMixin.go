package awsssm

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsssm/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::SSM::MaintenanceWindowTask` resource defines information about a task for an AWS Systems Manager maintenance window.
//
// For more information, see [RegisterTaskWithMaintenanceWindow](https://docs.aws.amazon.com/systems-manager/latest/APIReference/API_RegisterTaskWithMaintenanceWindow.html) in the *AWS Systems Manager API Reference* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssm as ssm } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const parameters: any;
//   declare const taskParameters: any;
//   const cfnMaintenanceWindowTaskPropsMixin = new ssm.CfnMaintenanceWindowTaskPropsMixin({
//     cutoffBehavior: 'cutoffBehavior',
//     description: 'description',
//     loggingInfo: {
//       region: 'region',
//       s3Bucket: 's3Bucket',
//       s3Prefix: 's3Prefix',
//     },
//     maxConcurrency: 'maxConcurrency',
//     maxErrors: 'maxErrors',
//     name: 'name',
//     priority: 123,
//     serviceRoleArn: 'serviceRoleArn',
//     targets: [{
//       key: 'key',
//       values: ['values'],
//     }],
//     taskArn: 'taskArn',
//     taskInvocationParameters: {
//       maintenanceWindowAutomationParameters: {
//         documentVersion: 'documentVersion',
//         parameters: parameters,
//       },
//       maintenanceWindowLambdaParameters: {
//         clientContext: 'clientContext',
//         payload: 'payload',
//         qualifier: 'qualifier',
//       },
//       maintenanceWindowRunCommandParameters: {
//         cloudWatchOutputConfig: {
//           cloudWatchLogGroupName: 'cloudWatchLogGroupName',
//           cloudWatchOutputEnabled: false,
//         },
//         comment: 'comment',
//         documentHash: 'documentHash',
//         documentHashType: 'documentHashType',
//         documentVersion: 'documentVersion',
//         notificationConfig: {
//           notificationArn: 'notificationArn',
//           notificationEvents: ['notificationEvents'],
//           notificationType: 'notificationType',
//         },
//         outputS3BucketName: 'outputS3BucketName',
//         outputS3KeyPrefix: 'outputS3KeyPrefix',
//         parameters: parameters,
//         serviceRoleArn: 'serviceRoleArn',
//         timeoutSeconds: 123,
//       },
//       maintenanceWindowStepFunctionsParameters: {
//         input: 'input',
//         name: 'name',
//       },
//     },
//     taskParameters: taskParameters,
//     taskType: 'taskType',
//     windowId: 'windowId',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-maintenancewindowtask.html
//
type CfnMaintenanceWindowTaskPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnMaintenanceWindowTaskMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnMaintenanceWindowTaskPropsMixin
type jsiiProxy_CfnMaintenanceWindowTaskPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnMaintenanceWindowTaskPropsMixin) Props() *CfnMaintenanceWindowTaskMixinProps {
	var returns *CfnMaintenanceWindowTaskMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMaintenanceWindowTaskPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SSM::MaintenanceWindowTask`.
func NewCfnMaintenanceWindowTaskPropsMixin(props *CfnMaintenanceWindowTaskMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnMaintenanceWindowTaskPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnMaintenanceWindowTaskPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnMaintenanceWindowTaskPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ssm.CfnMaintenanceWindowTaskPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SSM::MaintenanceWindowTask`.
func NewCfnMaintenanceWindowTaskPropsMixin_Override(c CfnMaintenanceWindowTaskPropsMixin, props *CfnMaintenanceWindowTaskMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ssm.CfnMaintenanceWindowTaskPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnMaintenanceWindowTaskPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMaintenanceWindowTaskPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ssm.CfnMaintenanceWindowTaskPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnMaintenanceWindowTaskPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ssm.CfnMaintenanceWindowTaskPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnMaintenanceWindowTaskPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnMaintenanceWindowTaskPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

