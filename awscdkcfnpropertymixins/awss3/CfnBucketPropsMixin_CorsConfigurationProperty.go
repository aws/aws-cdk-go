package awss3


// Describes the cross-origin access configuration for objects in an Amazon S3 bucket.
//
// For more information, see [Enabling Cross-Origin Resource Sharing](https://docs.aws.amazon.com/AmazonS3/latest/dev/cors.html) in the *Amazon S3 User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const corsConfigurationProperty: s3.CfnBucketPropsMixin.CorsConfigurationProperty = {
//     corsRules: [{
//       allowedHeaders: ['allowedHeaders'],
//       allowedMethods: ['allowedMethods'],
//       allowedOrigins: ['allowedOrigins'],
//       exposedHeaders: ['exposedHeaders'],
//       id: 'id',
//       maxAge: 123,
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-corsconfiguration.html
//
type CfnBucketPropsMixin_CorsConfigurationProperty struct {
	// A set of origins and methods (cross-origin access that you want to allow).
	//
	// You can add up to 100 rules to the configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-corsconfiguration.html#cfn-s3-bucket-corsconfiguration-corsrules
	//
	CorsRules interface{} `field:"optional" json:"corsRules" yaml:"corsRules"`
}

