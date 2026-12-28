package previewawssagemakerevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.sagemaker@SageMakerTransformJobStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const sageMakerTransformJobStateChangeProps: sagemaker_events.SageMakerTransformJobStateChange.SageMakerTransformJobStateChangeProps = {
//     creationTime: ['creationTime'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     modelName: ['modelName'],
//     tags: [{
//       key: ['key'],
//       value: ['value'],
//     }],
//     transformEndTime: ['transformEndTime'],
//     transformInput: {
//       compressionType: ['compressionType'],
//       contentType: ['contentType'],
//       dataSource: {
//         s3DataSource: {
//           s3DataType: ['s3DataType'],
//           s3Uri: ['s3Uri'],
//         },
//       },
//       splitType: ['splitType'],
//     },
//     transformJobArn: ['transformJobArn'],
//     transformJobName: ['transformJobName'],
//     transformJobStatus: ['transformJobStatus'],
//     transformOutput: {
//       assembleWith: ['assembleWith'],
//       s3OutputPath: ['s3OutputPath'],
//     },
//     transformResources: {
//       instanceCount: ['instanceCount'],
//       instanceType: ['instanceType'],
//     },
//     transformStartTime: ['transformStartTime'],
//   };
//
// Experimental.
type SageMakerTransformJobStateChange_SageMakerTransformJobStateChangeProps struct {
	// CreationTime property.
	//
	// Specify an array of string values to match this event if the actual value of CreationTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CreationTime *[]*string `field:"optional" json:"creationTime" yaml:"creationTime"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// ModelName property.
	//
	// Specify an array of string values to match this event if the actual value of ModelName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ModelName *[]*string `field:"optional" json:"modelName" yaml:"modelName"`
	// Tags property.
	//
	// Specify an array of string values to match this event if the actual value of Tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *[]*SageMakerTransformJobStateChange_Tags `field:"optional" json:"tags" yaml:"tags"`
	// TransformEndTime property.
	//
	// Specify an array of string values to match this event if the actual value of TransformEndTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformEndTime *[]*string `field:"optional" json:"transformEndTime" yaml:"transformEndTime"`
	// TransformInput property.
	//
	// Specify an array of string values to match this event if the actual value of TransformInput is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformInput *SageMakerTransformJobStateChange_TransformInput `field:"optional" json:"transformInput" yaml:"transformInput"`
	// TransformJobArn property.
	//
	// Specify an array of string values to match this event if the actual value of TransformJobArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformJobArn *[]*string `field:"optional" json:"transformJobArn" yaml:"transformJobArn"`
	// TransformJobName property.
	//
	// Specify an array of string values to match this event if the actual value of TransformJobName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformJobName *[]*string `field:"optional" json:"transformJobName" yaml:"transformJobName"`
	// TransformJobStatus property.
	//
	// Specify an array of string values to match this event if the actual value of TransformJobStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformJobStatus *[]*string `field:"optional" json:"transformJobStatus" yaml:"transformJobStatus"`
	// TransformOutput property.
	//
	// Specify an array of string values to match this event if the actual value of TransformOutput is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformOutput *SageMakerTransformJobStateChange_TransformOutput `field:"optional" json:"transformOutput" yaml:"transformOutput"`
	// TransformResources property.
	//
	// Specify an array of string values to match this event if the actual value of TransformResources is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformResources *SageMakerTransformJobStateChange_TransformResources `field:"optional" json:"transformResources" yaml:"transformResources"`
	// TransformStartTime property.
	//
	// Specify an array of string values to match this event if the actual value of TransformStartTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TransformStartTime *[]*string `field:"optional" json:"transformStartTime" yaml:"transformStartTime"`
}

