package awsstepfunctions

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsstepfunctions/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Provisions a state machine.
//
// A state machine consists of a collection of states that can do work ( `Task` states), determine to which states to transition next ( `Choice` states), stop an execution with an error ( `Fail` states), and so on. State machines are specified using a JSON-based, structured language.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_stepfunctions as stepfunctions } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const definition: any;
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnStateMachinePropsMixin = new stepfunctions.CfnStateMachinePropsMixin({
//     definition: definition,
//     definitionS3Location: {
//       bucket: 'bucket',
//       key: 'key',
//       version: 'version',
//     },
//     definitionString: 'definitionString',
//     definitionSubstitutions: {
//       definitionSubstitutionsKey: 'definitionSubstitutions',
//     },
//     encryptionConfiguration: {
//       kmsDataKeyReusePeriodSeconds: 123,
//       kmsKeyId: 'kmsKeyId',
//       type: 'type',
//     },
//     loggingConfiguration: {
//       destinations: [{
//         cloudWatchLogsLogGroup: {
//           logGroupArn: 'logGroupArn',
//         },
//       }],
//       includeExecutionData: false,
//       level: 'level',
//     },
//     roleArn: 'roleArn',
//     stateMachineName: 'stateMachineName',
//     stateMachineType: 'stateMachineType',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     tracingConfiguration: {
//       enabled: false,
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-stepfunctions-statemachine.html
//
type CfnStateMachinePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnStateMachineMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnStateMachinePropsMixin
type jsiiProxy_CfnStateMachinePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnStateMachinePropsMixin) Props() *CfnStateMachineMixinProps {
	var returns *CfnStateMachineMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnStateMachinePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::StepFunctions::StateMachine`.
func NewCfnStateMachinePropsMixin(props *CfnStateMachineMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnStateMachinePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnStateMachinePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnStateMachinePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_stepfunctions.CfnStateMachinePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::StepFunctions::StateMachine`.
func NewCfnStateMachinePropsMixin_Override(c CfnStateMachinePropsMixin, props *CfnStateMachineMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_stepfunctions.CfnStateMachinePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnStateMachinePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnStateMachinePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_stepfunctions.CfnStateMachinePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnStateMachinePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_stepfunctions.CfnStateMachinePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnStateMachinePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnStateMachinePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

