package awstransfer

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awstransfer/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Allows you to create a workflow with specified steps and step details the workflow invokes after file transfer completes.
//
// After creating a workflow, you can associate the workflow created with any transfer servers by specifying the `workflow-details` field in `CreateServer` and `UpdateServer` operations.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_transfer as transfer } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const copyStepDetails: any;
//   declare const customStepDetails: any;
//   declare const deleteStepDetails: any;
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const tagStepDetails: any;
//   const cfnWorkflowPropsMixin = new transfer.CfnWorkflowPropsMixin({
//     description: 'description',
//     onExceptionSteps: [{
//       copyStepDetails: copyStepDetails,
//       customStepDetails: customStepDetails,
//       decryptStepDetails: {
//         destinationFileLocation: {
//           efsFileLocation: {
//             fileSystemId: 'fileSystemId',
//             path: 'path',
//           },
//           s3FileLocation: {
//             bucket: 'bucket',
//             key: 'key',
//           },
//         },
//         name: 'name',
//         overwriteExisting: 'overwriteExisting',
//         sourceFileLocation: 'sourceFileLocation',
//         type: 'type',
//       },
//       deleteStepDetails: deleteStepDetails,
//       tagStepDetails: tagStepDetails,
//       type: 'type',
//     }],
//     steps: [{
//       copyStepDetails: copyStepDetails,
//       customStepDetails: customStepDetails,
//       decryptStepDetails: {
//         destinationFileLocation: {
//           efsFileLocation: {
//             fileSystemId: 'fileSystemId',
//             path: 'path',
//           },
//           s3FileLocation: {
//             bucket: 'bucket',
//             key: 'key',
//           },
//         },
//         name: 'name',
//         overwriteExisting: 'overwriteExisting',
//         sourceFileLocation: 'sourceFileLocation',
//         type: 'type',
//       },
//       deleteStepDetails: deleteStepDetails,
//       tagStepDetails: tagStepDetails,
//       type: 'type',
//     }],
//     structuredLogDestinations: ['structuredLogDestinations'],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transfer-workflow.html
//
type CfnWorkflowPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnWorkflowMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnWorkflowPropsMixin
type jsiiProxy_CfnWorkflowPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnWorkflowPropsMixin) Props() *CfnWorkflowMixinProps {
	var returns *CfnWorkflowMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnWorkflowPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Transfer::Workflow`.
func NewCfnWorkflowPropsMixin(props *CfnWorkflowMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnWorkflowPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnWorkflowPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnWorkflowPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_transfer.CfnWorkflowPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Transfer::Workflow`.
func NewCfnWorkflowPropsMixin_Override(c CfnWorkflowPropsMixin, props *CfnWorkflowMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_transfer.CfnWorkflowPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnWorkflowPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnWorkflowPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_transfer.CfnWorkflowPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnWorkflowPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_transfer.CfnWorkflowPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnWorkflowPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnWorkflowPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

