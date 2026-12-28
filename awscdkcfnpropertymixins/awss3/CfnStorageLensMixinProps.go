package awss3

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnStorageLensPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//
//   declare const sses3: any;
//   const cfnStorageLensMixinProps: s3.CfnStorageLensMixinProps = {
//     storageLensConfiguration: {
//       accountLevel: {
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
//         bucketLevel: {
//           activityMetrics: {
//             isEnabled: false,
//           },
//           advancedCostOptimizationMetrics: {
//             isEnabled: false,
//           },
//           advancedDataProtectionMetrics: {
//             isEnabled: false,
//           },
//           advancedPerformanceMetrics: {
//             isEnabled: false,
//           },
//           detailedStatusCodesMetrics: {
//             isEnabled: false,
//           },
//           prefixLevel: {
//             storageMetrics: {
//               isEnabled: false,
//               selectionCriteria: {
//                 delimiter: 'delimiter',
//                 maxDepth: 123,
//                 minStorageBytesPercentage: 123,
//               },
//             },
//           },
//         },
//         detailedStatusCodesMetrics: {
//           isEnabled: false,
//         },
//         storageLensGroupLevel: {
//           storageLensGroupSelectionCriteria: {
//             exclude: ['exclude'],
//             include: ['include'],
//           },
//         },
//       },
//       awsOrg: {
//         arn: 'arn',
//       },
//       costAndUsageReportsPublish: {
//         prefixLevel: {
//           isEnabled: false,
//           selectionCriteria: {
//             maxDepth: 123,
//             minDepth: 123,
//           },
//         },
//       },
//       dataExport: {
//         cloudWatchMetrics: {
//           isEnabled: false,
//         },
//         s3BucketDestination: {
//           accountId: 'accountId',
//           arn: 'arn',
//           encryption: {
//             ssekms: {
//               keyId: 'keyId',
//             },
//             sses3: sses3,
//           },
//           format: 'format',
//           outputSchemaVersion: 'outputSchemaVersion',
//           prefix: 'prefix',
//         },
//         storageLensTableDestination: {
//           encryption: {
//             ssekms: {
//               keyId: 'keyId',
//             },
//             sses3: sses3,
//           },
//           isEnabled: false,
//         },
//       },
//       exclude: {
//         buckets: ['buckets'],
//         regions: ['regions'],
//       },
//       expandedPrefixesDataExport: {
//         s3BucketDestination: {
//           accountId: 'accountId',
//           arn: 'arn',
//           encryption: {
//             ssekms: {
//               keyId: 'keyId',
//             },
//             sses3: sses3,
//           },
//           format: 'format',
//           outputSchemaVersion: 'outputSchemaVersion',
//           prefix: 'prefix',
//         },
//         storageLensTableDestination: {
//           encryption: {
//             ssekms: {
//               keyId: 'keyId',
//             },
//             sses3: sses3,
//           },
//           isEnabled: false,
//         },
//       },
//       id: 'id',
//       include: {
//         buckets: ['buckets'],
//         regions: ['regions'],
//       },
//       intAccessTiers: {
//         isEnabled: false,
//       },
//       isEnabled: false,
//       prefixDelimiter: 'prefixDelimiter',
//       storageLensArn: 'storageLensArn',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3-storagelens.html
//
type CfnStorageLensMixinProps struct {
	// This resource contains the details Amazon S3 Storage Lens configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3-storagelens.html#cfn-s3-storagelens-storagelensconfiguration
	//
	StorageLensConfiguration interface{} `field:"optional" json:"storageLensConfiguration" yaml:"storageLensConfiguration"`
	// A set of tags (key–value pairs) to associate with the Storage Lens configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3-storagelens.html#cfn-s3-storagelens-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

