package awss3


// This resource contains the details of the account-level metrics for Amazon S3 Storage Lens.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const accountLevelProperty: s3.CfnStorageLensPropsMixin.AccountLevelProperty = {
//     activityMetrics: {
//       isEnabled: false,
//     },
//     advancedCostOptimizationMetrics: {
//       isEnabled: false,
//     },
//     advancedDataProtectionMetrics: {
//       isEnabled: false,
//     },
//     advancedPerformanceMetrics: {
//       isEnabled: false,
//     },
//     bucketLevel: {
//       activityMetrics: {
//         isEnabled: false,
//       },
//       advancedCostOptimizationMetrics: {
//         isEnabled: false,
//       },
//       advancedDataProtectionMetrics: {
//         isEnabled: false,
//       },
//       advancedPerformanceMetrics: {
//         isEnabled: false,
//       },
//       detailedStatusCodesMetrics: {
//         isEnabled: false,
//       },
//       prefixLevel: {
//         storageMetrics: {
//           isEnabled: false,
//           selectionCriteria: {
//             delimiter: 'delimiter',
//             maxDepth: 123,
//             minStorageBytesPercentage: 123,
//           },
//         },
//       },
//     },
//     detailedStatusCodesMetrics: {
//       isEnabled: false,
//     },
//     storageLensGroupLevel: {
//       storageLensGroupSelectionCriteria: {
//         exclude: ['exclude'],
//         include: ['include'],
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-accountlevel.html
//
type CfnStorageLensPropsMixin_AccountLevelProperty struct {
	// This property contains the details of account-level activity metrics for S3 Storage Lens.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-accountlevel.html#cfn-s3-storagelens-accountlevel-activitymetrics
	//
	ActivityMetrics interface{} `field:"optional" json:"activityMetrics" yaml:"activityMetrics"`
	// This property contains the details of account-level advanced cost optimization metrics for S3 Storage Lens.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-accountlevel.html#cfn-s3-storagelens-accountlevel-advancedcostoptimizationmetrics
	//
	AdvancedCostOptimizationMetrics interface{} `field:"optional" json:"advancedCostOptimizationMetrics" yaml:"advancedCostOptimizationMetrics"`
	// This property contains the details of account-level advanced data protection metrics for S3 Storage Lens.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-accountlevel.html#cfn-s3-storagelens-accountlevel-advanceddataprotectionmetrics
	//
	AdvancedDataProtectionMetrics interface{} `field:"optional" json:"advancedDataProtectionMetrics" yaml:"advancedDataProtectionMetrics"`
	// This property contains the account-level details for S3 Storage Lens advanced performance metrics.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-accountlevel.html#cfn-s3-storagelens-accountlevel-advancedperformancemetrics
	//
	AdvancedPerformanceMetrics interface{} `field:"optional" json:"advancedPerformanceMetrics" yaml:"advancedPerformanceMetrics"`
	// This property contains the details of the account-level bucket-level configurations for Amazon S3 Storage Lens.
	//
	// To enable bucket-level configurations, make sure to also set the same metrics at the account level.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-accountlevel.html#cfn-s3-storagelens-accountlevel-bucketlevel
	//
	BucketLevel interface{} `field:"optional" json:"bucketLevel" yaml:"bucketLevel"`
	// This property contains the details of account-level detailed status code metrics for S3 Storage Lens.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-accountlevel.html#cfn-s3-storagelens-accountlevel-detailedstatuscodesmetrics
	//
	DetailedStatusCodesMetrics interface{} `field:"optional" json:"detailedStatusCodesMetrics" yaml:"detailedStatusCodesMetrics"`
	// This property determines the scope of Storage Lens group data that is displayed in the Storage Lens dashboard.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-accountlevel.html#cfn-s3-storagelens-accountlevel-storagelensgrouplevel
	//
	StorageLensGroupLevel interface{} `field:"optional" json:"storageLensGroupLevel" yaml:"storageLensGroupLevel"`
}

