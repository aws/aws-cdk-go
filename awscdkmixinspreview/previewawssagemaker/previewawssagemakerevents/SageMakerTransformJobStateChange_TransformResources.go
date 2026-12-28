package previewawssagemakerevents


// Type definition for TransformResources.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const transformResources: sagemaker_events.SageMakerTransformJobStateChange.TransformResources = {
//     instanceCount: ['instanceCount'],
//     instanceType: ['instanceType'],
//   };
//
// Experimental.
type SageMakerTransformJobStateChange_TransformResources struct {
	// InstanceCount property.
	//
	// Specify an array of string values to match this event if the actual value of InstanceCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceCount *[]*string `field:"optional" json:"instanceCount" yaml:"instanceCount"`
	// InstanceType property.
	//
	// Specify an array of string values to match this event if the actual value of InstanceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceType *[]*string `field:"optional" json:"instanceType" yaml:"instanceType"`
}

