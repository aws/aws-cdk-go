package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an inference experiment using the configurations specified in the request.
//
// Use this API to setup and schedule an experiment to compare model variants on a Amazon SageMaker inference endpoint. For more information about inference experiments, see [Shadow tests](https://docs.aws.amazon.com/sagemaker/latest/dg/shadow-tests.html) .
//
// Amazon SageMaker begins your experiment at the scheduled time and routes traffic to your endpoint's model variants based on your specified configuration.
//
// While the experiment is in progress or after it has concluded, you can view metrics that compare your model variants. For more information, see [View, monitor, and edit shadow tests](https://docs.aws.amazon.com/sagemaker/latest/dg/shadow-tests-view-monitor-edit.html) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnInferenceExperimentPropsMixin = new sagemaker.CfnInferenceExperimentPropsMixin({
//     dataStorageConfig: {
//       contentType: {
//         csvContentTypes: ['csvContentTypes'],
//         jsonContentTypes: ['jsonContentTypes'],
//       },
//       destination: 'destination',
//       kmsKey: 'kmsKey',
//     },
//     description: 'description',
//     desiredState: 'desiredState',
//     endpointName: 'endpointName',
//     kmsKey: 'kmsKey',
//     modelVariants: [{
//       infrastructureConfig: {
//         infrastructureType: 'infrastructureType',
//         realTimeInferenceConfig: {
//           instanceCount: 123,
//           instanceType: 'instanceType',
//         },
//       },
//       modelName: 'modelName',
//       variantName: 'variantName',
//     }],
//     name: 'name',
//     roleArn: 'roleArn',
//     schedule: {
//       endTime: 'endTime',
//       startTime: 'startTime',
//     },
//     shadowModeConfig: {
//       shadowModelVariants: [{
//         samplingPercentage: 123,
//         shadowModelVariantName: 'shadowModelVariantName',
//       }],
//       sourceModelVariantName: 'sourceModelVariantName',
//     },
//     statusReason: 'statusReason',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     type: 'type',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferenceexperiment.html
//
type CfnInferenceExperimentPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnInferenceExperimentMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnInferenceExperimentPropsMixin
type jsiiProxy_CfnInferenceExperimentPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnInferenceExperimentPropsMixin) Props() *CfnInferenceExperimentMixinProps {
	var returns *CfnInferenceExperimentMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnInferenceExperimentPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::InferenceExperiment`.
func NewCfnInferenceExperimentPropsMixin(props *CfnInferenceExperimentMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnInferenceExperimentPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnInferenceExperimentPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnInferenceExperimentPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnInferenceExperimentPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::InferenceExperiment`.
func NewCfnInferenceExperimentPropsMixin_Override(c CfnInferenceExperimentPropsMixin, props *CfnInferenceExperimentMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnInferenceExperimentPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnInferenceExperimentPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnInferenceExperimentPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnInferenceExperimentPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnInferenceExperimentPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnInferenceExperimentPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnInferenceExperimentPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnInferenceExperimentPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

