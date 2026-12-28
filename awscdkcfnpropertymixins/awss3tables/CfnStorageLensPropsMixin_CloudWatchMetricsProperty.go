package awss3tables


// Specifies whether Storage Lens metrics are published to CloudWatch.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   const cloudWatchMetricsProperty: s3tables.CfnStorageLensPropsMixin.CloudWatchMetricsProperty = {
//     isEnabled: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-cloudwatchmetrics.html
//
type CfnStorageLensPropsMixin_CloudWatchMetricsProperty struct {
	// Indicates whether CloudWatch publishing is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-cloudwatchmetrics.html#cfn-s3tables-storagelens-cloudwatchmetrics-isenabled
	//
	IsEnabled interface{} `field:"optional" json:"isEnabled" yaml:"isEnabled"`
}

