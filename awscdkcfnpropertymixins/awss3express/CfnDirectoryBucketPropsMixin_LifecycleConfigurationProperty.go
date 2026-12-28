package awss3express


// Container for lifecycle rules. You can add as many as 1000 rules.
//
// For more information see, [Creating and managing a lifecycle configuration for directory buckets](https://docs.aws.amazon.com/AmazonS3/latest/userguide/directory-buckets-objects-lifecycle.html          ) in the *Amazon S3 User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3express as s3express } from '@aws-cdk/cfn-property-mixins';
//   const lifecycleConfigurationProperty: s3express.CfnDirectoryBucketPropsMixin.LifecycleConfigurationProperty = {
//     rules: [{
//       abortIncompleteMultipartUpload: {
//         daysAfterInitiation: 123,
//       },
//       expirationInDays: 123,
//       id: 'id',
//       objectSizeGreaterThan: 'objectSizeGreaterThan',
//       objectSizeLessThan: 'objectSizeLessThan',
//       prefix: 'prefix',
//       status: 'status',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3express-directorybucket-lifecycleconfiguration.html
//
type CfnDirectoryBucketPropsMixin_LifecycleConfigurationProperty struct {
	// A lifecycle rule for individual objects in an Amazon S3 Express bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3express-directorybucket-lifecycleconfiguration.html#cfn-s3express-directorybucket-lifecycleconfiguration-rules
	//
	Rules interface{} `field:"optional" json:"rules" yaml:"rules"`
}

