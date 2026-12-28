package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnAlgorithmPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnAlgorithmMixinProps: sagemaker.CfnAlgorithmMixinProps = {
//     algorithmDescription: 'algorithmDescription',
//     algorithmName: 'algorithmName',
//     certifyForMarketplace: false,
//     inferenceSpecification: {
//       containers: [{
//         containerHostname: 'containerHostname',
//         environment: {
//           environmentKey: 'environment',
//         },
//         framework: 'framework',
//         frameworkVersion: 'frameworkVersion',
//         image: 'image',
//         imageDigest: 'imageDigest',
//         isCheckpoint: false,
//         modelInput: {
//           dataInputConfig: 'dataInputConfig',
//         },
//         nearestModelName: 'nearestModelName',
//       }],
//       supportedContentTypes: ['supportedContentTypes'],
//       supportedRealtimeInferenceInstanceTypes: ['supportedRealtimeInferenceInstanceTypes'],
//       supportedResponseMimeTypes: ['supportedResponseMimeTypes'],
//       supportedTransformInstanceTypes: ['supportedTransformInstanceTypes'],
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     trainingSpecification: {
//       metricDefinitions: [{
//         name: 'name',
//         regex: 'regex',
//       }],
//       supportedHyperParameters: [{
//         defaultValue: 'defaultValue',
//         description: 'description',
//         isRequired: false,
//         isTunable: false,
//         name: 'name',
//         range: {
//           categoricalParameterRangeSpecification: {
//             values: ['values'],
//           },
//           continuousParameterRangeSpecification: {
//             maxValue: 'maxValue',
//             minValue: 'minValue',
//           },
//           integerParameterRangeSpecification: {
//             maxValue: 'maxValue',
//             minValue: 'minValue',
//           },
//         },
//         type: 'type',
//       }],
//       supportedTrainingInstanceTypes: ['supportedTrainingInstanceTypes'],
//       supportedTuningJobObjectiveMetrics: [{
//         metricName: 'metricName',
//         type: 'type',
//       }],
//       supportsDistributedTraining: false,
//       trainingChannels: [{
//         description: 'description',
//         isRequired: false,
//         name: 'name',
//         supportedCompressionTypes: ['supportedCompressionTypes'],
//         supportedContentTypes: ['supportedContentTypes'],
//         supportedInputModes: ['supportedInputModes'],
//       }],
//       trainingImage: 'trainingImage',
//       trainingImageDigest: 'trainingImageDigest',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-algorithm.html
//
type CfnAlgorithmMixinProps struct {
	// A description of the algorithm.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-algorithm.html#cfn-sagemaker-algorithm-algorithmdescription
	//
	AlgorithmDescription *string `field:"optional" json:"algorithmDescription" yaml:"algorithmDescription"`
	// The name of the algorithm.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-algorithm.html#cfn-sagemaker-algorithm-algorithmname
	//
	AlgorithmName *string `field:"optional" json:"algorithmName" yaml:"algorithmName"`
	// Whether to certify the algorithm so that it can be listed in AWS Marketplace.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-algorithm.html#cfn-sagemaker-algorithm-certifyformarketplace
	//
	CertifyForMarketplace interface{} `field:"optional" json:"certifyForMarketplace" yaml:"certifyForMarketplace"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-algorithm.html#cfn-sagemaker-algorithm-inferencespecification
	//
	InferenceSpecification interface{} `field:"optional" json:"inferenceSpecification" yaml:"inferenceSpecification"`
	// An array of key-value pairs to apply to this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-algorithm.html#cfn-sagemaker-algorithm-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-algorithm.html#cfn-sagemaker-algorithm-trainingspecification
	//
	TrainingSpecification interface{} `field:"optional" json:"trainingSpecification" yaml:"trainingSpecification"`
}

