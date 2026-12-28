package awss3


// Prefix-level settings for publishing Amazon S3 Storage Lens metrics to AWS Cost and Usage Reports.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const costAndUsageReportsPrefixLevelProperty: s3.CfnStorageLensPropsMixin.CostAndUsageReportsPrefixLevelProperty = {
//     isEnabled: false,
//     selectionCriteria: {
//       maxDepth: 123,
//       minDepth: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-costandusagereportsprefixlevel.html
//
type CfnStorageLensPropsMixin_CostAndUsageReportsPrefixLevelProperty struct {
	// Specifies whether publishing prefix-level metrics to AWS Cost and Usage Reports is enabled or disabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-costandusagereportsprefixlevel.html#cfn-s3-storagelens-costandusagereportsprefixlevel-isenabled
	//
	IsEnabled interface{} `field:"optional" json:"isEnabled" yaml:"isEnabled"`
	// Selection criteria for the data that Amazon S3 Storage Lens publishes to AWS Cost and Usage Reports.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-costandusagereportsprefixlevel.html#cfn-s3-storagelens-costandusagereportsprefixlevel-selectioncriteria
	//
	SelectionCriteria interface{} `field:"optional" json:"selectionCriteria" yaml:"selectionCriteria"`
}

