package awsmsk


// S3 destination configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const s3DestinationConfigurationProperty: msk.CfnChannelPropsMixin.S3DestinationConfigurationProperty = {
//     dataFreshnessInSeconds: 123,
//     deadLetterQueueS3: {
//       bucketArn: 'bucketArn',
//       errorOutputPrefix: 'errorOutputPrefix',
//       expectedBucketOwner: 'expectedBucketOwner',
//     },
//     serviceExecutionRoleArn: 'serviceExecutionRoleArn',
//     storage: {
//       bucketArn: 'bucketArn',
//       compressionType: 'compressionType',
//       expectedBucketOwner: 'expectedBucketOwner',
//       outputKeyTemplate: 'outputKeyTemplate',
//       outputPrefix: 'outputPrefix',
//       storageClass: 'storageClass',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-channel-s3destinationconfiguration.html
//
type CfnChannelPropsMixin_S3DestinationConfigurationProperty struct {
	// Data freshness in seconds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-channel-s3destinationconfiguration.html#cfn-msk-channel-s3destinationconfiguration-datafreshnessinseconds
	//
	DataFreshnessInSeconds *float64 `field:"optional" json:"dataFreshnessInSeconds" yaml:"dataFreshnessInSeconds"`
	// Dead letter queue S3 configuration of the destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-channel-s3destinationconfiguration.html#cfn-msk-channel-s3destinationconfiguration-deadletterqueues3
	//
	DeadLetterQueueS3 interface{} `field:"optional" json:"deadLetterQueueS3" yaml:"deadLetterQueueS3"`
	// The Amazon Resource Name (ARN) of an IAM role used by MSK to access S3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-channel-s3destinationconfiguration.html#cfn-msk-channel-s3destinationconfiguration-serviceexecutionrolearn
	//
	ServiceExecutionRoleArn *string `field:"optional" json:"serviceExecutionRoleArn" yaml:"serviceExecutionRoleArn"`
	// S3 storage configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-channel-s3destinationconfiguration.html#cfn-msk-channel-s3destinationconfiguration-storage
	//
	Storage interface{} `field:"optional" json:"storage" yaml:"storage"`
}

