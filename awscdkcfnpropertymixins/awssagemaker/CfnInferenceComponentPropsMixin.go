package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an inference component, which is a SageMaker AI hosting object that you can use to deploy a model to an endpoint.
//
// In the inference component settings, you specify the model, the endpoint, and how the model utilizes the resources that the endpoint hosts. You can optimize resource utilization by tailoring how the required CPU cores, accelerators, and memory are allocated. You can deploy multiple inference components to an endpoint, where each inference component contains one model and the resource utilization needs for that individual model. After you deploy an inference component, you can directly invoke the associated model when you use the InvokeEndpoint API action.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnInferenceComponentPropsMixin = new sagemaker.CfnInferenceComponentPropsMixin({
//     deploymentConfig: {
//       autoRollbackConfiguration: {
//         alarms: [{
//           alarmName: 'alarmName',
//         }],
//       },
//       rollingUpdatePolicy: {
//         maximumBatchSize: {
//           type: 'type',
//           value: 123,
//         },
//         maximumExecutionTimeoutInSeconds: 123,
//         rollbackMaximumBatchSize: {
//           type: 'type',
//           value: 123,
//         },
//         waitIntervalInSeconds: 123,
//       },
//     },
//     endpointArn: 'endpointArn',
//     endpointName: 'endpointName',
//     inferenceComponentName: 'inferenceComponentName',
//     runtimeConfig: {
//       copyCount: 123,
//       currentCopyCount: 123,
//       desiredCopyCount: 123,
//       placementStatus: [{
//         currentCopyCount: 123,
//         instanceType: 'instanceType',
//       }],
//     },
//     specification: {
//       baseInferenceComponentName: 'baseInferenceComponentName',
//       computeResourceRequirements: {
//         maxMemoryRequiredInMb: 123,
//         minMemoryRequiredInMb: 123,
//         numberOfAcceleratorDevicesRequired: 123,
//         numberOfCpuCoresRequired: 123,
//       },
//       container: {
//         artifactUrl: 'artifactUrl',
//         containerMetricsConfig: {
//           metricsEndpoints: [{
//             metricPublishFrequencyInSeconds: 123,
//             metricsEndpointPath: 'metricsEndpointPath',
//           }],
//         },
//         deployedImage: {
//           resolutionTime: 'resolutionTime',
//           resolvedImage: 'resolvedImage',
//           specifiedImage: 'specifiedImage',
//         },
//         environment: {
//           environmentKey: 'environment',
//         },
//         image: 'image',
//       },
//       currentDataCacheConfig: {
//         enableCaching: false,
//       },
//       dataCacheConfig: {
//         enableCaching: false,
//       },
//       modelName: 'modelName',
//       schedulingConfig: {
//         availabilityZoneBalance: {
//           enforcementMode: 'enforcementMode',
//           maxImbalance: 123,
//         },
//         placementStrategy: 'placementStrategy',
//       },
//       startupParameters: {
//         containerStartupHealthCheckTimeoutInSeconds: 123,
//         modelDataDownloadTimeoutInSeconds: 123,
//       },
//     },
//     specifications: [{
//       computeResourceRequirements: {
//         maxMemoryRequiredInMb: 123,
//         minMemoryRequiredInMb: 123,
//         numberOfAcceleratorDevicesRequired: 123,
//         numberOfCpuCoresRequired: 123,
//       },
//       container: {
//         artifactUrl: 'artifactUrl',
//         containerMetricsConfig: {
//           metricsEndpoints: [{
//             metricPublishFrequencyInSeconds: 123,
//             metricsEndpointPath: 'metricsEndpointPath',
//           }],
//         },
//         environment: {
//           environmentKey: 'environment',
//         },
//         image: 'image',
//       },
//       currentDataCacheConfig: {
//         enableCaching: false,
//       },
//       dataCacheConfig: {
//         enableCaching: false,
//       },
//       instanceType: 'instanceType',
//       modelName: 'modelName',
//       schedulingConfig: {
//         availabilityZoneBalance: {
//           enforcementMode: 'enforcementMode',
//           maxImbalance: 123,
//         },
//         placementStrategy: 'placementStrategy',
//       },
//       startupParameters: {
//         containerStartupHealthCheckTimeoutInSeconds: 123,
//         modelDataDownloadTimeoutInSeconds: 123,
//       },
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     variantName: 'variantName',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencecomponent.html
//
type CfnInferenceComponentPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnInferenceComponentMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnInferenceComponentPropsMixin
type jsiiProxy_CfnInferenceComponentPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnInferenceComponentPropsMixin) Props() *CfnInferenceComponentMixinProps {
	var returns *CfnInferenceComponentMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnInferenceComponentPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::InferenceComponent`.
func NewCfnInferenceComponentPropsMixin(props *CfnInferenceComponentMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnInferenceComponentPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnInferenceComponentPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnInferenceComponentPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnInferenceComponentPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::InferenceComponent`.
func NewCfnInferenceComponentPropsMixin_Override(c CfnInferenceComponentPropsMixin, props *CfnInferenceComponentMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnInferenceComponentPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnInferenceComponentPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnInferenceComponentPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnInferenceComponentPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnInferenceComponentPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnInferenceComponentPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnInferenceComponentPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnInferenceComponentPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

