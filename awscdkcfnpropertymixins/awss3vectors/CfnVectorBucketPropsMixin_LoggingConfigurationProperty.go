package awss3vectors


// Describes where logs are stored and the prefix that Amazon S3 assigns to all log object keys for a vector bucket.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3vectors as s3vectors } from '@aws-cdk/cfn-property-mixins';
//   const loggingConfigurationProperty: s3vectors.CfnVectorBucketPropsMixin.LoggingConfigurationProperty = {
//     targetBucket: 'targetBucket',
//     targetObjectKeyFormat: {
//       partitionedPrefix: {
//         partitionDateSource: 'partitionDateSource',
//       },
//     },
//     targetPrefix: 'targetPrefix',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3vectors-vectorbucket-loggingconfiguration.html
//
type CfnVectorBucketPropsMixin_LoggingConfigurationProperty struct {
	// The name of the general purpose bucket that logs are delivered to.
	//
	// The bucket must be in the same AWS Region and owned by the same AWS account as the vector bucket. The bucket can't use SSE-KMS or DSSE-KMS default encryption, can't have S3 Object Lock enabled, and can't have Requester Pays enabled. You can deliver logs from multiple vector buckets to the same target bucket. In this case, choose a different TargetPrefix for each vector bucket so that you can tell their log objects apart.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3vectors-vectorbucket-loggingconfiguration.html#cfn-s3vectors-vectorbucket-loggingconfiguration-targetbucket
	//
	TargetBucket *string `field:"optional" json:"targetBucket" yaml:"targetBucket"`
	// The key format of the log objects.
	//
	// Only PartitionedPrefix is supported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3vectors-vectorbucket-loggingconfiguration.html#cfn-s3vectors-vectorbucket-loggingconfiguration-targetobjectkeyformat
	//
	TargetObjectKeyFormat interface{} `field:"optional" json:"targetObjectKeyFormat" yaml:"targetObjectKeyFormat"`
	// The prefix for the keys of the log objects that are delivered to the target bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3vectors-vectorbucket-loggingconfiguration.html#cfn-s3vectors-vectorbucket-loggingconfiguration-targetprefix
	//
	TargetPrefix *string `field:"optional" json:"targetPrefix" yaml:"targetPrefix"`
}

