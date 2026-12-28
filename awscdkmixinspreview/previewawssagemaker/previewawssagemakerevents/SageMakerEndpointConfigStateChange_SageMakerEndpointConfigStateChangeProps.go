package previewawssagemakerevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.sagemaker@SageMakerEndpointConfigStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const sageMakerEndpointConfigStateChangeProps: sagemaker_events.SageMakerEndpointConfigStateChange.SageMakerEndpointConfigStateChangeProps = {
//     creationTime: ['creationTime'],
//     endpointConfigArn: ['endpointConfigArn'],
//     endpointConfigName: ['endpointConfigName'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     productionVariants: [{
//       initialInstanceCount: ['initialInstanceCount'],
//       initialVariantWeight: ['initialVariantWeight'],
//       instanceType: ['instanceType'],
//       modelName: ['modelName'],
//       variantName: ['variantName'],
//     }],
//     tags: [{
//       key: ['key'],
//       value: ['value'],
//     }],
//   };
//
// Experimental.
type SageMakerEndpointConfigStateChange_SageMakerEndpointConfigStateChangeProps struct {
	// CreationTime property.
	//
	// Specify an array of string values to match this event if the actual value of CreationTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CreationTime *[]*string `field:"optional" json:"creationTime" yaml:"creationTime"`
	// EndpointConfigArn property.
	//
	// Specify an array of string values to match this event if the actual value of EndpointConfigArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EndpointConfigArn *[]*string `field:"optional" json:"endpointConfigArn" yaml:"endpointConfigArn"`
	// EndpointConfigName property.
	//
	// Specify an array of string values to match this event if the actual value of EndpointConfigName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EndpointConfigName *[]*string `field:"optional" json:"endpointConfigName" yaml:"endpointConfigName"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// ProductionVariants property.
	//
	// Specify an array of string values to match this event if the actual value of ProductionVariants is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ProductionVariants *[]*SageMakerEndpointConfigStateChange_SageMakerEndpointConfigStateChangeItem `field:"optional" json:"productionVariants" yaml:"productionVariants"`
	// Tags property.
	//
	// Specify an array of string values to match this event if the actual value of Tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *[]*SageMakerEndpointConfigStateChange_Tags `field:"optional" json:"tags" yaml:"tags"`
}

