package previewawssagemakerevents


// Type definition for TrainingJobDefinitionItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const trainingJobDefinitionItem: sagemaker_events.SageMakerHyperParameterTuningJobStateChange.TrainingJobDefinitionItem = {
//     channelName: ['channelName'],
//     compressionType: ['compressionType'],
//     contentType: ['contentType'],
//     dataSource: {
//       s3DataSource: {
//         s3DataDistributionType: ['s3DataDistributionType'],
//         s3DataType: ['s3DataType'],
//         s3Uri: ['s3Uri'],
//       },
//     },
//     recordWrapperType: ['recordWrapperType'],
//   };
//
// Experimental.
type SageMakerHyperParameterTuningJobStateChange_TrainingJobDefinitionItem struct {
	// ChannelName property.
	//
	// Specify an array of string values to match this event if the actual value of ChannelName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ChannelName *[]*string `field:"optional" json:"channelName" yaml:"channelName"`
	// CompressionType property.
	//
	// Specify an array of string values to match this event if the actual value of CompressionType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CompressionType *[]*string `field:"optional" json:"compressionType" yaml:"compressionType"`
	// ContentType property.
	//
	// Specify an array of string values to match this event if the actual value of ContentType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContentType *[]*string `field:"optional" json:"contentType" yaml:"contentType"`
	// DataSource property.
	//
	// Specify an array of string values to match this event if the actual value of DataSource is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DataSource *SageMakerHyperParameterTuningJobStateChange_DataSource `field:"optional" json:"dataSource" yaml:"dataSource"`
	// RecordWrapperType property.
	//
	// Specify an array of string values to match this event if the actual value of RecordWrapperType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RecordWrapperType *[]*string `field:"optional" json:"recordWrapperType" yaml:"recordWrapperType"`
}

