package awss3tables


// Specifies where Storage Lens metrics are exported.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   dataExportProperty := &DataExportProperty{
//   	CloudWatchMetrics: &CloudWatchMetricsProperty{
//   		IsEnabled: jsii.Boolean(false),
//   	},
//   	S3BucketDestination: &S3BucketDestinationProperty{
//   		AccountId: jsii.String("accountId"),
//   		Arn: jsii.String("arn"),
//   		Format: jsii.String("format"),
//   		OutputSchemaVersion: jsii.String("outputSchemaVersion"),
//
//   		// the properties below are optional
//   		Encryption: &EncryptionConfigurationProperty{
//   			SseAlgorithm: jsii.String("sseAlgorithm"),
//
//   			// the properties below are optional
//   			KmsKeyArn: jsii.String("kmsKeyArn"),
//   		},
//   		Prefix: jsii.String("prefix"),
//   	},
//   	StorageLensTableDestination: &StorageLensTableDestinationProperty{
//   		IsEnabled: jsii.Boolean(false),
//
//   		// the properties below are optional
//   		Encryption: &EncryptionConfigurationProperty{
//   			SseAlgorithm: jsii.String("sseAlgorithm"),
//
//   			// the properties below are optional
//   			KmsKeyArn: jsii.String("kmsKeyArn"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-dataexport.html
//
type CfnStorageLens_DataExportProperty struct {
	// Specifies whether Storage Lens metrics are published to CloudWatch.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-dataexport.html#cfn-s3tables-storagelens-dataexport-cloudwatchmetrics
	//
	CloudWatchMetrics interface{} `field:"optional" json:"cloudWatchMetrics" yaml:"cloudWatchMetrics"`
	// Specifies the general purpose S3 bucket destination for the Storage Lens metrics export.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-dataexport.html#cfn-s3tables-storagelens-dataexport-s3bucketdestination
	//
	S3BucketDestination interface{} `field:"optional" json:"s3BucketDestination" yaml:"s3BucketDestination"`
	// Specifies whether Storage Lens metrics are exported to S3 Tables in the account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-dataexport.html#cfn-s3tables-storagelens-dataexport-storagelenstabledestination
	//
	StorageLensTableDestination interface{} `field:"optional" json:"storageLensTableDestination" yaml:"storageLensTableDestination"`
}

