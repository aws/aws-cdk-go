package awss3


// This is the property of the Amazon S3 Storage Lens configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//
//   declare const sses3: any;
//   const storageLensConfigurationProperty: s3.CfnStorageLensPropsMixin.StorageLensConfigurationProperty = {
//     accountLevel: {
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
//       bucketLevel: {
//         activityMetrics: {
//           isEnabled: false,
//         },
//         advancedCostOptimizationMetrics: {
//           isEnabled: false,
//         },
//         advancedDataProtectionMetrics: {
//           isEnabled: false,
//         },
//         advancedPerformanceMetrics: {
//           isEnabled: false,
//         },
//         detailedStatusCodesMetrics: {
//           isEnabled: false,
//         },
//         prefixLevel: {
//           storageMetrics: {
//             isEnabled: false,
//             selectionCriteria: {
//               delimiter: 'delimiter',
//               maxDepth: 123,
//               minStorageBytesPercentage: 123,
//             },
//           },
//         },
//       },
//       detailedStatusCodesMetrics: {
//         isEnabled: false,
//       },
//       storageLensGroupLevel: {
//         storageLensGroupSelectionCriteria: {
//           exclude: ['exclude'],
//           include: ['include'],
//         },
//       },
//     },
//     awsOrg: {
//       arn: 'arn',
//     },
//     costAndUsageReportsPublish: {
//       prefixLevel: {
//         isEnabled: false,
//         selectionCriteria: {
//           maxDepth: 123,
//           minDepth: 123,
//         },
//       },
//     },
//     dataExport: {
//       cloudWatchMetrics: {
//         isEnabled: false,
//       },
//       s3BucketDestination: {
//         accountId: 'accountId',
//         arn: 'arn',
//         encryption: {
//           ssekms: {
//             keyId: 'keyId',
//           },
//           sses3: sses3,
//         },
//         format: 'format',
//         outputSchemaVersion: 'outputSchemaVersion',
//         prefix: 'prefix',
//       },
//       storageLensTableDestination: {
//         encryption: {
//           ssekms: {
//             keyId: 'keyId',
//           },
//           sses3: sses3,
//         },
//         isEnabled: false,
//       },
//     },
//     exclude: {
//       buckets: ['buckets'],
//       regions: ['regions'],
//     },
//     expandedPrefixesDataExport: {
//       s3BucketDestination: {
//         accountId: 'accountId',
//         arn: 'arn',
//         encryption: {
//           ssekms: {
//             keyId: 'keyId',
//           },
//           sses3: sses3,
//         },
//         format: 'format',
//         outputSchemaVersion: 'outputSchemaVersion',
//         prefix: 'prefix',
//       },
//       storageLensTableDestination: {
//         encryption: {
//           ssekms: {
//             keyId: 'keyId',
//           },
//           sses3: sses3,
//         },
//         isEnabled: false,
//       },
//     },
//     id: 'id',
//     include: {
//       buckets: ['buckets'],
//       regions: ['regions'],
//     },
//     intAccessTiers: {
//       isEnabled: false,
//     },
//     isEnabled: false,
//     prefixDelimiter: 'prefixDelimiter',
//     storageLensArn: 'storageLensArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html
//
type CfnStorageLensPropsMixin_StorageLensConfigurationProperty struct {
	// This property contains the details of the account-level metrics for Amazon S3 Storage Lens configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-accountlevel
	//
	AccountLevel interface{} `field:"optional" json:"accountLevel" yaml:"accountLevel"`
	// This property contains the details of the AWS Organization for the S3 Storage Lens configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-awsorg
	//
	AwsOrg interface{} `field:"optional" json:"awsOrg" yaml:"awsOrg"`
	// Settings for publishing Amazon S3 Storage Lens metrics to AWS Cost and Usage Reports.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-costandusagereportspublish
	//
	CostAndUsageReportsPublish interface{} `field:"optional" json:"costAndUsageReportsPublish" yaml:"costAndUsageReportsPublish"`
	// This property contains the details of this S3 Storage Lens configuration's metrics export.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-dataexport
	//
	DataExport interface{} `field:"optional" json:"dataExport" yaml:"dataExport"`
	// This property contains the details of the bucket and or Regions excluded for Amazon S3 Storage Lens configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-exclude
	//
	Exclude interface{} `field:"optional" json:"exclude" yaml:"exclude"`
	// This property configures your S3 Storage Lens expanded prefixes metrics report.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-expandedprefixesdataexport
	//
	ExpandedPrefixesDataExport interface{} `field:"optional" json:"expandedPrefixesDataExport" yaml:"expandedPrefixesDataExport"`
	// This property contains the details of the ID of the S3 Storage Lens configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-id
	//
	Id *string `field:"optional" json:"id" yaml:"id"`
	// This property contains the details of the bucket and or Regions included for Amazon S3 Storage Lens configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-include
	//
	Include interface{} `field:"optional" json:"include" yaml:"include"`
	// Metric breakdown per Intelligent-Tiering access tiers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-intaccesstiers
	//
	IntAccessTiers interface{} `field:"optional" json:"intAccessTiers" yaml:"intAccessTiers"`
	// This property contains the details of whether the Amazon S3 Storage Lens configuration is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-isenabled
	//
	IsEnabled interface{} `field:"optional" json:"isEnabled" yaml:"isEnabled"`
	// The delimiter to divide S3 key into hierarchy of prefixes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-prefixdelimiter
	//
	PrefixDelimiter *string `field:"optional" json:"prefixDelimiter" yaml:"prefixDelimiter"`
	// This property contains the details of the ARN of the S3 Storage Lens configuration.
	//
	// This property is read-only.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-storagelensconfiguration.html#cfn-s3-storagelens-storagelensconfiguration-storagelensarn
	//
	StorageLensArn *string `field:"optional" json:"storageLensArn" yaml:"storageLensArn"`
}

