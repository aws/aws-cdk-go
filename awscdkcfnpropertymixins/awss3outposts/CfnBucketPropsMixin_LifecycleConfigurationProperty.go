package awss3outposts


// The container for the lifecycle configuration for the objects stored in an S3 on Outposts bucket.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3outposts as s3outposts } from '@aws-cdk/cfn-property-mixins';
//
//   declare const filter: any;
//   const lifecycleConfigurationProperty: s3outposts.CfnBucketPropsMixin.LifecycleConfigurationProperty = {
//     rules: [{
//       abortIncompleteMultipartUpload: {
//         daysAfterInitiation: 123,
//       },
//       expirationDate: 'expirationDate',
//       expirationInDays: 123,
//       filter: filter,
//       id: 'id',
//       status: 'status',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3outposts-bucket-lifecycleconfiguration.html
//
type CfnBucketPropsMixin_LifecycleConfigurationProperty struct {
	// The container for the lifecycle configuration rules for the objects stored in the S3 on Outposts bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3outposts-bucket-lifecycleconfiguration.html#cfn-s3outposts-bucket-lifecycleconfiguration-rules
	//
	Rules interface{} `field:"optional" json:"rules" yaml:"rules"`
}

