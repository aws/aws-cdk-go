package awss3tables

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnStorageLens`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnStorageLensProps := &CfnStorageLensProps{
//   	AdvancedMetricsCategories: &[]*string{
//   		jsii.String("advancedMetricsCategories"),
//   	},
//   	IsEnabled: jsii.Boolean(false),
//   	StorageLensConfigurationId: jsii.String("storageLensConfigurationId"),
//
//   	// the properties below are optional
//   	AwsOrg: &AwsOrgProperty{
//   		Arn: jsii.String("arn"),
//   	},
//   	DataExport: &DataExportProperty{
//   		CloudWatchMetrics: &CloudWatchMetricsProperty{
//   			IsEnabled: jsii.Boolean(false),
//   		},
//   		S3BucketDestination: &S3BucketDestinationProperty{
//   			AccountId: jsii.String("accountId"),
//   			Arn: jsii.String("arn"),
//   			Format: jsii.String("format"),
//   			OutputSchemaVersion: jsii.String("outputSchemaVersion"),
//
//   			// the properties below are optional
//   			Encryption: &EncryptionConfigurationProperty{
//   				SseAlgorithm: jsii.String("sseAlgorithm"),
//
//   				// the properties below are optional
//   				KmsKeyArn: jsii.String("kmsKeyArn"),
//   			},
//   			Prefix: jsii.String("prefix"),
//   		},
//   		StorageLensTableDestination: &StorageLensTableDestinationProperty{
//   			IsEnabled: jsii.Boolean(false),
//
//   			// the properties below are optional
//   			Encryption: &EncryptionConfigurationProperty{
//   				SseAlgorithm: jsii.String("sseAlgorithm"),
//
//   				// the properties below are optional
//   				KmsKeyArn: jsii.String("kmsKeyArn"),
//   			},
//   		},
//   	},
//   	Exclude: &StorageLensScopeProperty{
//   		Regions: &[]*string{
//   			jsii.String("regions"),
//   		},
//   		TableBuckets: &[]*string{
//   			jsii.String("tableBuckets"),
//   		},
//   	},
//   	Include: &StorageLensScopeProperty{
//   		Regions: &[]*string{
//   			jsii.String("regions"),
//   		},
//   		TableBuckets: &[]*string{
//   			jsii.String("tableBuckets"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html
//
type CfnStorageLensProps struct {
	// The advanced metrics categories enabled for the Storage Lens configuration.
	//
	// An empty list enables free metrics only.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-advancedmetricscategories
	//
	AdvancedMetricsCategories *[]*string `field:"required" json:"advancedMetricsCategories" yaml:"advancedMetricsCategories"`
	// Indicates whether the Storage Lens configuration is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-isenabled
	//
	IsEnabled interface{} `field:"required" json:"isEnabled" yaml:"isEnabled"`
	// The customer-provided identifier of the Storage Lens configuration.
	//
	// Unique within the account and region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-storagelensconfigurationid
	//
	StorageLensConfigurationId *string `field:"required" json:"storageLensConfigurationId" yaml:"storageLensConfigurationId"`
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
	// User tags (key-value pairs) to associate with the Storage Lens configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html#cfn-s3tables-storagelens-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

