package awss3tables

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnStorageLensPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnStorageLensMixinProps := &CfnStorageLensMixinProps{
//   	AdvancedMetricsCategories: &[]*string{
//   		jsii.String("advancedMetricsCategories"),
//   	},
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
//   			Encryption: &EncryptionConfigurationProperty{
//   				KmsKeyArn: jsii.String("kmsKeyArn"),
//   				SseAlgorithm: jsii.String("sseAlgorithm"),
//   			},
//   			Format: jsii.String("format"),
//   			OutputSchemaVersion: jsii.String("outputSchemaVersion"),
//   			Prefix: jsii.String("prefix"),
//   		},
//   		StorageLensTableDestination: &StorageLensTableDestinationProperty{
//   			Encryption: &EncryptionConfigurationProperty{
//   				KmsKeyArn: jsii.String("kmsKeyArn"),
//   				SseAlgorithm: jsii.String("sseAlgorithm"),
//   			},
//   			IsEnabled: jsii.Boolean(false),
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
//   	IsEnabled: jsii.Boolean(false),
//   	StorageLensConfigurationId: jsii.String("storageLensConfigurationId"),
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

