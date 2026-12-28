package awss3


// Settings for publishing Amazon S3 Storage Lens metrics to AWS Cost and Usage Reports.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const costAndUsageReportsPublishProperty: s3.CfnStorageLensPropsMixin.CostAndUsageReportsPublishProperty = {
//     prefixLevel: {
//       isEnabled: false,
//       selectionCriteria: {
//         maxDepth: 123,
//         minDepth: 123,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-costandusagereportspublish.html
//
type CfnStorageLensPropsMixin_CostAndUsageReportsPublishProperty struct {
	// Prefix-level settings for publishing Amazon S3 Storage Lens metrics to AWS Cost and Usage Reports.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-costandusagereportspublish.html#cfn-s3-storagelens-costandusagereportspublish-prefixlevel
	//
	PrefixLevel interface{} `field:"optional" json:"prefixLevel" yaml:"prefixLevel"`
}

