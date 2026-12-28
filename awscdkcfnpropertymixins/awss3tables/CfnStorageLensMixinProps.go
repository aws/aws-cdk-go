package awss3tables

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnStorageLensPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   const cfnStorageLensMixinProps: s3tables.CfnStorageLensMixinProps = {
//     advancedMetricsCategories: ['advancedMetricsCategories'],
//     awsOrg: {
//       arn: 'arn',
//     },
//     dataExport: {
//       cloudWatchMetrics: {
//         isEnabled: false,
//       },
//       s3BucketDestination: {
//         accountId: 'accountId',
//         arn: 'arn',
//         encryption: {
//           kmsKeyArn: 'kmsKeyArn',
//           sseAlgorithm: 'sseAlgorithm',
//         },
//         format: 'format',
//         outputSchemaVersion: 'outputSchemaVersion',
//         prefix: 'prefix',
//       },
//       storageLensTableDestination: {
//         encryption: {
//           kmsKeyArn: 'kmsKeyArn',
//           sseAlgorithm: 'sseAlgorithm',
//         },
//         isEnabled: false,
//       },
//     },
//     exclude: {
//       regions: ['regions'],
//       tableBuckets: ['tableBuckets'],
//     },
//     include: {
//       regions: ['regions'],
//       tableBuckets: ['tableBuckets'],
//     },
//     isEnabled: false,
//     storageLensConfigurationId: 'storageLensConfigurationId',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html
//
type CfnStorageLensMixinProps struct {
	// The advanced metrics categories enabled for the Storage Lens configuration.
	//
	// An empty list enables free metrics only.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-advancedmetricscategories
	//
	AdvancedMetricsCategories *[]*string `field:"optional" json:"advancedMetricsCategories" yaml:"advancedMetricsCategories"`
	// Specifies the AWS Organization for an organization-level Storage Lens configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-awsorg
	//
	AwsOrg interface{} `field:"optional" json:"awsOrg" yaml:"awsOrg"`
	// Specifies where Storage Lens metrics are exported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-dataexport
	//
	DataExport interface{} `field:"optional" json:"dataExport" yaml:"dataExport"`
	// Specifies a set of table buckets and regions that scope the Storage Lens configuration.
	//
	// Include and Exclude cannot both be set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-exclude
	//
	Exclude interface{} `field:"optional" json:"exclude" yaml:"exclude"`
	// Specifies a set of table buckets and regions that scope the Storage Lens configuration.
	//
	// Include and Exclude cannot both be set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-include
	//
	Include interface{} `field:"optional" json:"include" yaml:"include"`
	// Indicates whether the Storage Lens configuration is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-isenabled
	//
	IsEnabled interface{} `field:"optional" json:"isEnabled" yaml:"isEnabled"`
	// The customer-provided identifier of the Storage Lens configuration.
	//
	// Unique within the account and region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-storagelensconfigurationid
	//
	StorageLensConfigurationId *string `field:"optional" json:"storageLensConfigurationId" yaml:"storageLensConfigurationId"`
	// User tags (key-value pairs) to associate with the Storage Lens configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

