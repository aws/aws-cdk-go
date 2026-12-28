package awss3


// A property for S3 Storage Lens advanced performance metrics.
//
// Advanced performance metrics provide insights into application performance such as access patterns and network originality metrics.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const advancedPerformanceMetricsProperty: s3.CfnStorageLensPropsMixin.AdvancedPerformanceMetricsProperty = {
//     isEnabled: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-advancedperformancemetrics.html
//
type CfnStorageLensPropsMixin_AdvancedPerformanceMetricsProperty struct {
	// This property indicates whether the advanced performance metrics are enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-advancedperformancemetrics.html#cfn-s3-storagelens-advancedperformancemetrics-isenabled
	//
	IsEnabled interface{} `field:"optional" json:"isEnabled" yaml:"isEnabled"`
}

