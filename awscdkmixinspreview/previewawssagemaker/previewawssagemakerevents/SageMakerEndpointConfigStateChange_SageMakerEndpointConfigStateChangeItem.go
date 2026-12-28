package previewawssagemakerevents


// Type definition for SageMakerEndpointConfigStateChangeItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const sageMakerEndpointConfigStateChangeItem: sagemaker_events.SageMakerEndpointConfigStateChange.SageMakerEndpointConfigStateChangeItem = {
//     initialInstanceCount: ['initialInstanceCount'],
//     initialVariantWeight: ['initialVariantWeight'],
//     instanceType: ['instanceType'],
//     modelName: ['modelName'],
//     variantName: ['variantName'],
//   };
//
// Experimental.
type SageMakerEndpointConfigStateChange_SageMakerEndpointConfigStateChangeItem struct {
	// InitialInstanceCount property.
	//
	// Specify an array of string values to match this event if the actual value of InitialInstanceCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InitialInstanceCount *[]*string `field:"optional" json:"initialInstanceCount" yaml:"initialInstanceCount"`
	// InitialVariantWeight property.
	//
	// Specify an array of string values to match this event if the actual value of InitialVariantWeight is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InitialVariantWeight *[]*string `field:"optional" json:"initialVariantWeight" yaml:"initialVariantWeight"`
	// InstanceType property.
	//
	// Specify an array of string values to match this event if the actual value of InstanceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceType *[]*string `field:"optional" json:"instanceType" yaml:"instanceType"`
	// ModelName property.
	//
	// Specify an array of string values to match this event if the actual value of ModelName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ModelName *[]*string `field:"optional" json:"modelName" yaml:"modelName"`
	// VariantName property.
	//
	// Specify an array of string values to match this event if the actual value of VariantName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VariantName *[]*string `field:"optional" json:"variantName" yaml:"variantName"`
}

