package awssagemaker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const trainingSpecificationProperty: sagemaker.CfnAlgorithmPropsMixin.TrainingSpecificationProperty = {
//     metricDefinitions: [{
//       name: 'name',
//       regex: 'regex',
//     }],
//     supportedHyperParameters: [{
//       defaultValue: 'defaultValue',
//       description: 'description',
//       isRequired: false,
//       isTunable: false,
//       name: 'name',
//       range: {
//         categoricalParameterRangeSpecification: {
//           values: ['values'],
//         },
//         continuousParameterRangeSpecification: {
//           maxValue: 'maxValue',
//           minValue: 'minValue',
//         },
//         integerParameterRangeSpecification: {
//           maxValue: 'maxValue',
//           minValue: 'minValue',
//         },
//       },
//       type: 'type',
//     }],
//     supportedTrainingInstanceTypes: ['supportedTrainingInstanceTypes'],
//     supportedTuningJobObjectiveMetrics: [{
//       metricName: 'metricName',
//       type: 'type',
//     }],
//     supportsDistributedTraining: false,
//     trainingChannels: [{
//       description: 'description',
//       isRequired: false,
//       name: 'name',
//       supportedCompressionTypes: ['supportedCompressionTypes'],
//       supportedContentTypes: ['supportedContentTypes'],
//       supportedInputModes: ['supportedInputModes'],
//     }],
//     trainingImage: 'trainingImage',
//     trainingImageDigest: 'trainingImageDigest',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-trainingspecification.html
//
type CfnAlgorithmPropsMixin_TrainingSpecificationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-trainingspecification.html#cfn-sagemaker-algorithm-trainingspecification-metricdefinitions
	//
	MetricDefinitions interface{} `field:"optional" json:"metricDefinitions" yaml:"metricDefinitions"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-trainingspecification.html#cfn-sagemaker-algorithm-trainingspecification-supportedhyperparameters
	//
	SupportedHyperParameters interface{} `field:"optional" json:"supportedHyperParameters" yaml:"supportedHyperParameters"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-trainingspecification.html#cfn-sagemaker-algorithm-trainingspecification-supportedtraininginstancetypes
	//
	SupportedTrainingInstanceTypes *[]*string `field:"optional" json:"supportedTrainingInstanceTypes" yaml:"supportedTrainingInstanceTypes"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-trainingspecification.html#cfn-sagemaker-algorithm-trainingspecification-supportedtuningjobobjectivemetrics
	//
	SupportedTuningJobObjectiveMetrics interface{} `field:"optional" json:"supportedTuningJobObjectiveMetrics" yaml:"supportedTuningJobObjectiveMetrics"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-trainingspecification.html#cfn-sagemaker-algorithm-trainingspecification-supportsdistributedtraining
	//
	SupportsDistributedTraining interface{} `field:"optional" json:"supportsDistributedTraining" yaml:"supportsDistributedTraining"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-trainingspecification.html#cfn-sagemaker-algorithm-trainingspecification-trainingchannels
	//
	TrainingChannels interface{} `field:"optional" json:"trainingChannels" yaml:"trainingChannels"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-trainingspecification.html#cfn-sagemaker-algorithm-trainingspecification-trainingimage
	//
	TrainingImage *string `field:"optional" json:"trainingImage" yaml:"trainingImage"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-algorithm-trainingspecification.html#cfn-sagemaker-algorithm-trainingspecification-trainingimagedigest
	//
	TrainingImageDigest *string `field:"optional" json:"trainingImageDigest" yaml:"trainingImageDigest"`
}

