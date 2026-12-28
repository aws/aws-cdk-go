package awss3tables

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnTableBucket`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnTableBucketProps := &CfnTableBucketProps{
//   	TableBucketName: jsii.String("tableBucketName"),
//
//   	// the properties below are optional
//   	EncryptionConfiguration: &EncryptionConfigurationProperty{
//   		KmsKeyArn: jsii.String("kmsKeyArn"),
//   		SseAlgorithm: jsii.String("sseAlgorithm"),
//   	},
//   	LoggingConfiguration: &LoggingConfigurationProperty{
//   		TargetBucket: jsii.String("targetBucket"),
//   		TargetObjectKeyFormat: &TargetObjectKeyFormatProperty{
//   			PartitionedPrefix: &PartitionedPrefixProperty{
//   				PartitionDateSource: jsii.String("partitionDateSource"),
//   			},
//   		},
//   		TargetPrefix: jsii.String("targetPrefix"),
//   	},
//   	MetricsConfiguration: &MetricsConfigurationProperty{
//   		Status: jsii.String("status"),
//   	},
//   	ReplicationConfiguration: &ReplicationConfigurationProperty{
//   		Role: jsii.String("role"),
//   		Rules: &[]interface{}{
//   			&ReplicationRuleProperty{
//   				Destinations: &[]interface{}{
//   					&ReplicationDestinationProperty{
//   						DestinationTableBucketArn: jsii.String("destinationTableBucketArn"),
//
//   						// the properties below are optional
//   						Metrics: &ReplicationMetricsProperty{
//   							Status: jsii.String("status"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
//   	StorageClassConfiguration: &StorageClassConfigurationProperty{
//   		StorageClass: jsii.String("storageClass"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	UnreferencedFileRemoval: &UnreferencedFileRemovalProperty{
//   		NoncurrentDays: jsii.Number(123),
//   		Status: jsii.String("status"),
//   		UnreferencedDays: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-tablebucket.html
//
type CfnTableBucketProps struct {
	// The name for the table bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-tablebucket.html#cfn-s3tables-tablebucket-tablebucketname
	//
	TableBucketName *string `field:"required" json:"tableBucketName" yaml:"tableBucketName"`
	// Configuration specifying how data should be encrypted.
	//
	// This structure defines the encryption algorithm and optional KMS key to be used for server-side encryption.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-tablebucket.html#cfn-s3tables-tablebucket-encryptionconfiguration
	//
	EncryptionConfiguration interface{} `field:"optional" json:"encryptionConfiguration" yaml:"encryptionConfiguration"`
	// Describes where logs are stored and the prefix that Amazon S3 assigns to all log object keys for a table bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-tablebucket.html#cfn-s3tables-tablebucket-loggingconfiguration
	//
	LoggingConfiguration interface{} `field:"optional" json:"loggingConfiguration" yaml:"loggingConfiguration"`
	// Settings governing the Metric configuration for the table bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-tablebucket.html#cfn-s3tables-tablebucket-metricsconfiguration
	//
	MetricsConfiguration interface{} `field:"optional" json:"metricsConfiguration" yaml:"metricsConfiguration"`
	// Specifies replication configuration for the table bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-tablebucket.html#cfn-s3tables-tablebucket-replicationconfiguration
	//
	ReplicationConfiguration interface{} `field:"optional" json:"replicationConfiguration" yaml:"replicationConfiguration"`
	// The configuration details for the storage class of tables or table buckets.
	//
	// This allows you to optimize storage costs by selecting the appropriate storage class based on your access patterns and performance requirements.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-tablebucket.html#cfn-s3tables-tablebucket-storageclassconfiguration
	//
	StorageClassConfiguration interface{} `field:"optional" json:"storageClassConfiguration" yaml:"storageClassConfiguration"`
	// User tags (key-value pairs) to associate with the table bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-tablebucket.html#cfn-s3tables-tablebucket-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The unreferenced file removal settings for your table bucket.
	//
	// Unreferenced file removal identifies and deletes all objects that are not referenced by any table snapshots. For more information, see the [*Amazon S3 User Guide*](https://docs.aws.amazon.com/AmazonS3/latest/userguide/s3-table-buckets-maintenance.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-tablebucket.html#cfn-s3tables-tablebucket-unreferencedfileremoval
	//
	UnreferencedFileRemoval interface{} `field:"optional" json:"unreferencedFileRemoval" yaml:"unreferencedFileRemoval"`
}

