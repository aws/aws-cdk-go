package awss3


// Creates a V2 Amazon S3 Metadata configuration of a general purpose bucket.
//
// For more information, see [Accelerating data discovery with S3 Metadata](https://docs.aws.amazon.com/AmazonS3/latest/userguide/metadata-tables-overview.html) in the *Amazon S3 User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const metadataConfigurationProperty: s3.CfnBucketPropsMixin.MetadataConfigurationProperty = {
//     annotationTableConfiguration: {
//       configurationState: 'configurationState',
//       encryptionConfiguration: {
//         kmsKeyArn: 'kmsKeyArn',
//         sseAlgorithm: 'sseAlgorithm',
//       },
//       role: 'role',
//       tableArn: 'tableArn',
//       tableName: 'tableName',
//     },
//     destination: {
//       tableBucketArn: 'tableBucketArn',
//       tableBucketType: 'tableBucketType',
//       tableNamespace: 'tableNamespace',
//     },
//     inventoryTableConfiguration: {
//       configurationState: 'configurationState',
//       encryptionConfiguration: {
//         kmsKeyArn: 'kmsKeyArn',
//         sseAlgorithm: 'sseAlgorithm',
//       },
//       tableArn: 'tableArn',
//       tableName: 'tableName',
//     },
//     journalTableConfiguration: {
//       encryptionConfiguration: {
//         kmsKeyArn: 'kmsKeyArn',
//         sseAlgorithm: 'sseAlgorithm',
//       },
//       recordExpiration: {
//         days: 123,
//         expiration: 'expiration',
//       },
//       tableArn: 'tableArn',
//       tableName: 'tableName',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-metadataconfiguration.html
//
type CfnBucketPropsMixin_MetadataConfigurationProperty struct {
	// The annotation table configuration for an S3 Metadata configuration.
	//
	// The annotation table tracks all annotations on objects in your bucket so that you can query annotation data at scale.
	//   If you've disabled your annotation table configuration and now want to re-enable it, you must first manually delete the old annotation table from your AWS managed table bucket. Otherwise, the newly re-enabled annotation table configuration will enter a failed state because the annotation table already exists in the table bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-metadataconfiguration.html#cfn-s3-bucket-metadataconfiguration-annotationtableconfiguration
	//
	AnnotationTableConfiguration interface{} `field:"optional" json:"annotationTableConfiguration" yaml:"annotationTableConfiguration"`
	// The destination information for the S3 Metadata configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-metadataconfiguration.html#cfn-s3-bucket-metadataconfiguration-destination
	//
	Destination interface{} `field:"optional" json:"destination" yaml:"destination"`
	// The inventory table configuration for a metadata configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-metadataconfiguration.html#cfn-s3-bucket-metadataconfiguration-inventorytableconfiguration
	//
	InventoryTableConfiguration interface{} `field:"optional" json:"inventoryTableConfiguration" yaml:"inventoryTableConfiguration"`
	// The journal table configuration for a metadata configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-metadataconfiguration.html#cfn-s3-bucket-metadataconfiguration-journaltableconfiguration
	//
	JournalTableConfiguration interface{} `field:"optional" json:"journalTableConfiguration" yaml:"journalTableConfiguration"`
}

