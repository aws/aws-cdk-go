package awss3vectors


// The key format of the log objects.
//
// Only PartitionedPrefix is supported.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3vectors as s3vectors } from '@aws-cdk/cfn-property-mixins';
//   const targetObjectKeyFormatProperty: s3vectors.CfnVectorBucketPropsMixin.TargetObjectKeyFormatProperty = {
//     partitionedPrefix: {
//       partitionDateSource: 'partitionDateSource',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3vectors-vectorbucket-targetobjectkeyformat.html
//
type CfnVectorBucketPropsMixin_TargetObjectKeyFormatProperty struct {
	// Amazon S3 keys for log objects are partitioned in the following format: [TargetPrefix][SourceAccountId]/[SourceRegion]/[SourceVectorBucket]/[YYYY]/[MM]/[DD]/[YYYY]-[MM]-[DD]-[hh]-[mm]-[ss]-[UniqueString].
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3vectors-vectorbucket-targetobjectkeyformat.html#cfn-s3vectors-vectorbucket-targetobjectkeyformat-partitionedprefix
	//
	PartitionedPrefix interface{} `field:"optional" json:"partitionedPrefix" yaml:"partitionedPrefix"`
}

