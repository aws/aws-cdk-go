package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnInferenceComponentPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnInferenceComponentMixinProps: sagemaker.CfnInferenceComponentMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencecomponent.html
//
type CfnInferenceComponentMixinProps struct {
	// The deployment configuration for an endpoint, which contains the desired deployment strategy and rollback configurations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencecomponent.html#cfn-sagemaker-inferencecomponent-deploymentconfig
	//
	DeploymentConfig interface{} `field:"optional" json:"deploymentConfig" yaml:"deploymentConfig"`
	// The Amazon Resource Name (ARN) of the endpoint that hosts the inference component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencecomponent.html#cfn-sagemaker-inferencecomponent-endpointarn
	//
	EndpointArn *string `field:"optional" json:"endpointArn" yaml:"endpointArn"`
	// The name of the endpoint that hosts the inference component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencecomponent.html#cfn-sagemaker-inferencecomponent-endpointname
	//
	EndpointName *string `field:"optional" json:"endpointName" yaml:"endpointName"`
	// The name of the inference component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencecomponent.html#cfn-sagemaker-inferencecomponent-inferencecomponentname
	//
	InferenceComponentName *string `field:"optional" json:"inferenceComponentName" yaml:"inferenceComponentName"`
	// The runtime config for the inference component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencecomponent.html#cfn-sagemaker-inferencecomponent-runtimeconfig
	//
	RuntimeConfig interface{} `field:"optional" json:"runtimeConfig" yaml:"runtimeConfig"`
	// The specification for the inference component, for an endpoint with a single instance type.
	//
	// Specify exactly one of Specification or Specifications. InstanceType is not accepted here; use Specifications for per instance type configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencecomponent.html#cfn-sagemaker-inferencecomponent-specification
	//
	Specification interface{} `field:"optional" json:"specification" yaml:"specification"`
	// A list of specification objects for the inference component, one per instance type.
	//
	// The service requires at least two entries; use the singular Specification for a single instance type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencecomponent.html#cfn-sagemaker-inferencecomponent-specifications
	//
	Specifications interface{} `field:"optional" json:"specifications" yaml:"specifications"`
	// An array of tags to apply to the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencecomponent.html#cfn-sagemaker-inferencecomponent-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The name of the production variant that hosts the inference component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencecomponent.html#cfn-sagemaker-inferencecomponent-variantname
	//
	VariantName *string `field:"optional" json:"variantName" yaml:"variantName"`
}

