package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::SageMaker::EndpointConfig` resource creates a configuration for an Amazon SageMaker endpoint.
//
// For more information, see [CreateEndpointConfig](https://docs.aws.amazon.com/sagemaker/latest/dg/API_CreateEndpointConfig.html) in the *SageMaker Developer Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnEndpointConfigPropsMixin = new sagemaker.CfnEndpointConfigPropsMixin({
//     asyncInferenceConfig: {
//       clientConfig: {
//         maxConcurrentInvocationsPerInstance: 123,
//       },
//       outputConfig: {
//         kmsKeyId: 'kmsKeyId',
//         notificationConfig: {
//           errorTopic: 'errorTopic',
//           includeInferenceResponseIn: ['includeInferenceResponseIn'],
//           successTopic: 'successTopic',
//         },
//         s3FailurePath: 's3FailurePath',
//         s3OutputPath: 's3OutputPath',
//       },
//     },
//     crossRegionTrafficConfig: {
//       maxCrossRegionPercentPerEndpoint: 123,
//       maxInvocationsPerSecondPerInstance: 123,
//     },
//     dataCaptureConfig: {
//       captureContentTypeHeader: {
//         csvContentTypes: ['csvContentTypes'],
//         jsonContentTypes: ['jsonContentTypes'],
//       },
//       captureOptions: [{
//         captureMode: 'captureMode',
//       }],
//       destinationS3Uri: 'destinationS3Uri',
//       enableCapture: false,
//       initialSamplingPercentage: 123,
//       kmsKeyId: 'kmsKeyId',
//     },
//     enableNetworkIsolation: false,
//     endpointConfigName: 'endpointConfigName',
//     executionRoleArn: 'executionRoleArn',
//     explainerConfig: {
//       clarifyExplainerConfig: {
//         enableExplanations: 'enableExplanations',
//         inferenceConfig: {
//           contentTemplate: 'contentTemplate',
//           featureHeaders: ['featureHeaders'],
//           featuresAttribute: 'featuresAttribute',
//           featureTypes: ['featureTypes'],
//           labelAttribute: 'labelAttribute',
//           labelHeaders: ['labelHeaders'],
//           labelIndex: 123,
//           maxPayloadInMb: 123,
//           maxRecordCount: 123,
//           probabilityAttribute: 'probabilityAttribute',
//           probabilityIndex: 123,
//         },
//         shapConfig: {
//           numberOfSamples: 123,
//           seed: 123,
//           shapBaselineConfig: {
//             mimeType: 'mimeType',
//             shapBaseline: 'shapBaseline',
//             shapBaselineUri: 'shapBaselineUri',
//           },
//           textConfig: {
//             granularity: 'granularity',
//             language: 'language',
//           },
//           useLogit: false,
//         },
//       },
//     },
//     kmsKeyId: 'kmsKeyId',
//     metricsConfig: {
//       enableDetailedObservability: false,
//       enableEnhancedMetrics: false,
//       metricPublishFrequencyInSeconds: 123,
//     },
//     productionVariants: [{
//       acceleratorType: 'acceleratorType',
//       capacityReservationConfig: {
//         capacityReservationPreference: 'capacityReservationPreference',
//         mlReservationArn: 'mlReservationArn',
//       },
//       containerStartupHealthCheckTimeoutInSeconds: 123,
//       coreDumpConfig: {
//         destinationS3Uri: 'destinationS3Uri',
//         kmsKeyId: 'kmsKeyId',
//       },
//       enableSsmAccess: false,
//       inferenceAmiVersion: 'inferenceAmiVersion',
//       initialInstanceCount: 123,
//       initialVariantWeight: 123,
//       instancePools: [{
//         instanceType: 'instanceType',
//         modelNameOverride: 'modelNameOverride',
//         priority: 123,
//       }],
//       instanceType: 'instanceType',
//       managedInstanceScaling: {
//         maxInstanceCount: 123,
//         minInstanceCount: 123,
//         scaleInPolicy: {
//           cooldownInMinutes: 123,
//           maximumStepSize: 123,
//           strategy: 'strategy',
//         },
//         status: 'status',
//       },
//       modelDataDownloadTimeoutInSeconds: 123,
//       modelName: 'modelName',
//       routingConfig: {
//         prefixAwareRoutingConfig: {
//           concurrencyThreshold: 123,
//           prefixLength: 123,
//         },
//         routingStrategy: 'routingStrategy',
//       },
//       serverlessConfig: {
//         maxConcurrency: 123,
//         memorySizeInMb: 123,
//         provisionedConcurrency: 123,
//       },
//       variantInstanceProvisionTimeoutInSeconds: 123,
//       variantName: 'variantName',
//       volumeSizeInGb: 123,
//     }],
//     shadowProductionVariants: [{
//       acceleratorType: 'acceleratorType',
//       capacityReservationConfig: {
//         capacityReservationPreference: 'capacityReservationPreference',
//         mlReservationArn: 'mlReservationArn',
//       },
//       containerStartupHealthCheckTimeoutInSeconds: 123,
//       coreDumpConfig: {
//         destinationS3Uri: 'destinationS3Uri',
//         kmsKeyId: 'kmsKeyId',
//       },
//       enableSsmAccess: false,
//       inferenceAmiVersion: 'inferenceAmiVersion',
//       initialInstanceCount: 123,
//       initialVariantWeight: 123,
//       instancePools: [{
//         instanceType: 'instanceType',
//         modelNameOverride: 'modelNameOverride',
//         priority: 123,
//       }],
//       instanceType: 'instanceType',
//       managedInstanceScaling: {
//         maxInstanceCount: 123,
//         minInstanceCount: 123,
//         scaleInPolicy: {
//           cooldownInMinutes: 123,
//           maximumStepSize: 123,
//           strategy: 'strategy',
//         },
//         status: 'status',
//       },
//       modelDataDownloadTimeoutInSeconds: 123,
//       modelName: 'modelName',
//       routingConfig: {
//         prefixAwareRoutingConfig: {
//           concurrencyThreshold: 123,
//           prefixLength: 123,
//         },
//         routingStrategy: 'routingStrategy',
//       },
//       serverlessConfig: {
//         maxConcurrency: 123,
//         memorySizeInMb: 123,
//         provisionedConcurrency: 123,
//       },
//       variantInstanceProvisionTimeoutInSeconds: 123,
//       variantName: 'variantName',
//       volumeSizeInGb: 123,
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     vpcConfig: {
//       securityGroupIds: ['securityGroupIds'],
//       subnets: ['subnets'],
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html
//
type CfnEndpointConfigPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnEndpointConfigMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnEndpointConfigPropsMixin
type jsiiProxy_CfnEndpointConfigPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnEndpointConfigPropsMixin) Props() *CfnEndpointConfigMixinProps {
	var returns *CfnEndpointConfigMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnEndpointConfigPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::EndpointConfig`.
func NewCfnEndpointConfigPropsMixin(props *CfnEndpointConfigMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnEndpointConfigPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnEndpointConfigPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnEndpointConfigPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnEndpointConfigPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::EndpointConfig`.
func NewCfnEndpointConfigPropsMixin_Override(c CfnEndpointConfigPropsMixin, props *CfnEndpointConfigMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnEndpointConfigPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnEndpointConfigPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnEndpointConfigPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnEndpointConfigPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnEndpointConfigPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnEndpointConfigPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnEndpointConfigPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnEndpointConfigPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

