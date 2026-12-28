package previewawssagemakerevents


// Type definition for RequestParametersItem_2.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const requestParametersItem2: sagemaker_events.AWSAPICallViaCloudTrail.RequestParametersItem2 = {
//     channelName: ['channelName'],
//     contentType: ['contentType'],
//     dataSource: {
//       s3DataSource: {
//         s3DataDistributionType: ['s3DataDistributionType'],
//         s3DataType: ['s3DataType'],
//         s3Uri: ['s3Uri'],
//       },
//     },
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParametersItem2 struct {
	// channelName property.
	//
	// Specify an array of string values to match this event if the actual value of channelName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ChannelName *[]*string `field:"optional" json:"channelName" yaml:"channelName"`
	// contentType property.
	//
	// Specify an array of string values to match this event if the actual value of contentType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContentType *[]*string `field:"optional" json:"contentType" yaml:"contentType"`
	// dataSource property.
	//
	// Specify an array of string values to match this event if the actual value of dataSource is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DataSource *AWSAPICallViaCloudTrail_DataSource1 `field:"optional" json:"dataSource" yaml:"dataSource"`
}

