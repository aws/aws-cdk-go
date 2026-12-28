package previewawssagemakerevents


// Type definition for SageMakerTrainingJobStateChangeItem_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const sageMakerTrainingJobStateChangeItem1: sagemaker_events.SageMakerTrainingJobStateChange.SageMakerTrainingJobStateChangeItem1 = {
//     startTime: ['startTime'],
//     status: ['status'],
//     statusMessage: ['statusMessage'],
//   };
//
// Experimental.
type SageMakerTrainingJobStateChange_SageMakerTrainingJobStateChangeItem1 struct {
	// StartTime property.
	//
	// Specify an array of string values to match this event if the actual value of StartTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StartTime *[]*string `field:"optional" json:"startTime" yaml:"startTime"`
	// Status property.
	//
	// Specify an array of string values to match this event if the actual value of Status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Status *[]*string `field:"optional" json:"status" yaml:"status"`
	// StatusMessage property.
	//
	// Specify an array of string values to match this event if the actual value of StatusMessage is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StatusMessage *[]*string `field:"optional" json:"statusMessage" yaml:"statusMessage"`
}

