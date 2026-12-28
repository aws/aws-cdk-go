package previewawssagemakerevents


// Type definition for RequestParametersItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const requestParametersItem: sagemaker_events.AWSAPICallViaCloudTrail.RequestParametersItem = {
//     initialInstanceCount: ['initialInstanceCount'],
//     initialVariantWeight: ['initialVariantWeight'],
//     instanceType: ['instanceType'],
//     modelName: ['modelName'],
//     variantName: ['variantName'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParametersItem struct {
	// initialInstanceCount property.
	//
	// Specify an array of string values to match this event if the actual value of initialInstanceCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InitialInstanceCount *[]*string `field:"optional" json:"initialInstanceCount" yaml:"initialInstanceCount"`
	// initialVariantWeight property.
	//
	// Specify an array of string values to match this event if the actual value of initialVariantWeight is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InitialVariantWeight *[]*string `field:"optional" json:"initialVariantWeight" yaml:"initialVariantWeight"`
	// instanceType property.
	//
	// Specify an array of string values to match this event if the actual value of instanceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceType *[]*string `field:"optional" json:"instanceType" yaml:"instanceType"`
	// modelName property.
	//
	// Specify an array of string values to match this event if the actual value of modelName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ModelName *[]*string `field:"optional" json:"modelName" yaml:"modelName"`
	// variantName property.
	//
	// Specify an array of string values to match this event if the actual value of variantName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VariantName *[]*string `field:"optional" json:"variantName" yaml:"variantName"`
}

