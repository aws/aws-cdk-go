package awssagemaker


// The training details of the model.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const trainingDetailsProperty: sagemaker.CfnModelCardPropsMixin.TrainingDetailsProperty = {
//     objectiveFunction: {
//       function: {
//         condition: 'condition',
//         facet: 'facet',
//         function: 'function',
//       },
//       notes: 'notes',
//     },
//     trainingJobDetails: {
//       hyperParameters: [{
//         name: 'name',
//         value: 'value',
//       }],
//       trainingArn: 'trainingArn',
//       trainingDatasets: ['trainingDatasets'],
//       trainingEnvironment: {
//         containerImage: ['containerImage'],
//       },
//       trainingMetrics: [{
//         name: 'name',
//         notes: 'notes',
//         value: 123,
//       }],
//       userProvidedHyperParameters: [{
//         name: 'name',
//         value: 'value',
//       }],
//       userProvidedTrainingMetrics: [{
//         name: 'name',
//         notes: 'notes',
//         value: 123,
//       }],
//     },
//     trainingObservations: 'trainingObservations',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-trainingdetails.html
//
type CfnModelCardPropsMixin_TrainingDetailsProperty struct {
	// The function that is optimized during model training.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-trainingdetails.html#cfn-sagemaker-modelcard-trainingdetails-objectivefunction
	//
	ObjectiveFunction interface{} `field:"optional" json:"objectiveFunction" yaml:"objectiveFunction"`
	// Details about any associated training jobs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-trainingdetails.html#cfn-sagemaker-modelcard-trainingdetails-trainingjobdetails
	//
	TrainingJobDetails interface{} `field:"optional" json:"trainingJobDetails" yaml:"trainingJobDetails"`
	// Any observations about training.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-trainingdetails.html#cfn-sagemaker-modelcard-trainingdetails-trainingobservations
	//
	TrainingObservations *string `field:"optional" json:"trainingObservations" yaml:"trainingObservations"`
}

