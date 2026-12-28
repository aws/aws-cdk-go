package awss3


// This resource contains the details of the AWS Organization for Amazon S3 Storage Lens.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const awsOrgProperty: s3.CfnStorageLensPropsMixin.AwsOrgProperty = {
//     arn: 'arn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-awsorg.html
//
type CfnStorageLensPropsMixin_AwsOrgProperty struct {
	// This resource contains the ARN of the AWS Organization.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-awsorg.html#cfn-s3-storagelens-awsorg-arn
	//
	Arn *string `field:"optional" json:"arn" yaml:"arn"`
}

