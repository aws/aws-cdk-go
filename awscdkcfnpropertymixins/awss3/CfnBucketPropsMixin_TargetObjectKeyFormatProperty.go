package awss3


// Amazon S3 key format for log objects.
//
// Only one format, PartitionedPrefix or SimplePrefix, is allowed.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//
//   declare const simplePrefix: any;
//   const targetObjectKeyFormatProperty: s3.CfnBucketPropsMixin.TargetObjectKeyFormatProperty = {
//     partitionedPrefix: {
//       partitionDateSource: 'partitionDateSource',
//     },
//     simplePrefix: simplePrefix,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-targetobjectkeyformat.html
//
type CfnBucketPropsMixin_TargetObjectKeyFormatProperty struct {
	// Partitioned S3 key for log objects.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-targetobjectkeyformat.html#cfn-s3-bucket-targetobjectkeyformat-partitionedprefix
	//
	PartitionedPrefix interface{} `field:"optional" json:"partitionedPrefix" yaml:"partitionedPrefix"`
	// To use the simple format for S3 keys for log objects.
	//
	// To specify SimplePrefix format, set SimplePrefix to {}.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-targetobjectkeyformat.html#cfn-s3-bucket-targetobjectkeyformat-simpleprefix
	//
	SimplePrefix interface{} `field:"optional" json:"simplePrefix" yaml:"simplePrefix"`
}

