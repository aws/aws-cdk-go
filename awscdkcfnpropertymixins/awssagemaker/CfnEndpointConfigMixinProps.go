package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnEndpointConfigPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnEndpointConfigMixinProps: sagemaker.CfnEndpointConfigMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html
//
type CfnEndpointConfigMixinProps struct {
	// Specifies configuration for how an endpoint performs asynchronous inference.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-asyncinferenceconfig
	//
	AsyncInferenceConfig interface{} `field:"optional" json:"asyncInferenceConfig" yaml:"asyncInferenceConfig"`
	// Limits the requests per second that the endpoint accepts from other AWS Regions.
	//
	// The limit is MaxCrossRegionPercentPerEndpoint percent of MaxInvocationsPerSecondPerInstance multiplied by the number of InService instances, shared by all production variants and inference components of the endpoint. Requests from the endpoint's own Region are not counted. Not supported with serverless variants or AsyncInferenceConfig. If you don't specify it, requests from other Regions are not limited.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-crossregiontrafficconfig
	//
	CrossRegionTrafficConfig interface{} `field:"optional" json:"crossRegionTrafficConfig" yaml:"crossRegionTrafficConfig"`
	// Specifies how to capture endpoint data for model monitor.
	//
	// The data capture configuration applies to all production variants hosted at the endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-datacaptureconfig
	//
	DataCaptureConfig interface{} `field:"optional" json:"dataCaptureConfig" yaml:"dataCaptureConfig"`
	// Sets whether all model containers deployed to the endpoint are isolated.
	//
	// If they are, no inbound or outbound network calls can be made to or from the model containers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-enablenetworkisolation
	//
	EnableNetworkIsolation interface{} `field:"optional" json:"enableNetworkIsolation" yaml:"enableNetworkIsolation"`
	// The name of the endpoint configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-endpointconfigname
	//
	EndpointConfigName *string `field:"optional" json:"endpointConfigName" yaml:"endpointConfigName"`
	// The Amazon Resource Name (ARN) of an IAM role that Amazon SageMaker AI can assume to perform actions on your behalf.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-executionrolearn
	//
	ExecutionRoleArn *string `field:"optional" json:"executionRoleArn" yaml:"executionRoleArn"`
	// A parameter to activate explainers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-explainerconfig
	//
	ExplainerConfig interface{} `field:"optional" json:"explainerConfig" yaml:"explainerConfig"`
	// The Amazon Resource Name (ARN) of an AWS Key Management Service key that Amazon SageMaker uses to encrypt data on the storage volume attached to the ML compute instance that hosts the endpoint.
	//
	// - Key ID: `1234abcd-12ab-34cd-56ef-1234567890ab`
	// - Key ARN: `arn:aws:kms:us-west-2:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab`
	// - Alias name: `alias/ExampleAlias`
	// - Alias name ARN: `arn:aws:kms:us-west-2:111122223333:alias/ExampleAlias`
	//
	// The KMS key policy must grant permission to the IAM role that you specify in your `CreateEndpoint` , `UpdateEndpoint` requests. For more information, refer to the AWS Key Management Service section [Using Key Policies in AWS KMS](https://docs.aws.amazon.com//kms/latest/developerguide/key-policies.html)
	//
	// > Certain Nitro-based instances include local storage, dependent on the instance type. Local storage volumes are encrypted using a hardware module on the instance. You can't request a `KmsKeyId` when using an instance type with local storage. If any of the models that you specify in the `ProductionVariants` parameter use nitro-based instances with local storage, do not specify a value for the `KmsKeyId` parameter. If you specify a value for `KmsKeyId` when using any nitro-based instances with local storage, the call to `CreateEndpointConfig` fails.
	// >
	// > For a list of instance types that support local instance storage, see [Instance Store Volumes](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html#instance-store-volumes) .
	// >
	// > For more information about local instance storage encryption, see [SSD Instance Store Volumes](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ssd-instance-store.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-kmskeyid
	//
	KmsKeyId *string `field:"optional" json:"kmsKeyId" yaml:"kmsKeyId"`
	// Specifies the metrics that the endpoint publishes to Amazon CloudWatch, the frequency of publication, and whether to enable enhanced or detailed observability metrics.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-metricsconfig
	//
	MetricsConfig interface{} `field:"optional" json:"metricsConfig" yaml:"metricsConfig"`
	// A list of `ProductionVariant` objects, one for each model that you want to host at this endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-productionvariants
	//
	ProductionVariants interface{} `field:"optional" json:"productionVariants" yaml:"productionVariants"`
	// Array of `ProductionVariant` objects.
	//
	// There is one for each model that you want to host at this endpoint in shadow mode with production traffic replicated from the model specified on `ProductionVariants` . If you use this field, you can only specify one variant for `ProductionVariants` and one variant for `ShadowProductionVariants` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-shadowproductionvariants
	//
	ShadowProductionVariants interface{} `field:"optional" json:"shadowProductionVariants" yaml:"shadowProductionVariants"`
	// A list of key-value pairs to apply to this resource.
	//
	// For more information, see [Resource Tag](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resource-tags.html) and [Using Cost Allocation Tags](https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/cost-alloc-tags.html#allocation-what) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Specifies an Amazon Virtual Private Cloud (VPC) that your SageMaker jobs, hosted models, and compute resources have access to.
	//
	// You can control access to and from your resources by configuring a VPC.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointconfig.html#cfn-sagemaker-endpointconfig-vpcconfig
	//
	VpcConfig interface{} `field:"optional" json:"vpcConfig" yaml:"vpcConfig"`
}

