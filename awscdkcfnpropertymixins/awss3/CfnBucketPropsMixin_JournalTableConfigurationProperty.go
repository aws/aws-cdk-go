package awss3


// The journal table configuration for an S3 Metadata configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const journalTableConfigurationProperty: s3.CfnBucketPropsMixin.JournalTableConfigurationProperty = {
//     encryptionConfiguration: {
//       kmsKeyArn: 'kmsKeyArn',
//       sseAlgorithm: 'sseAlgorithm',
//     },
//     recordExpiration: {
//       days: 123,
//       expiration: 'expiration',
//     },
//     tableArn: 'tableArn',
//     tableName: 'tableName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-journaltableconfiguration.html
//
type CfnBucketPropsMixin_JournalTableConfigurationProperty struct {
	// The encryption configuration for the journal table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-journaltableconfiguration.html#cfn-s3-bucket-journaltableconfiguration-encryptionconfiguration
	//
	EncryptionConfiguration interface{} `field:"optional" json:"encryptionConfiguration" yaml:"encryptionConfiguration"`
	// The journal table record expiration settings for the journal table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-journaltableconfiguration.html#cfn-s3-bucket-journaltableconfiguration-recordexpiration
	//
	RecordExpiration interface{} `field:"optional" json:"recordExpiration" yaml:"recordExpiration"`
	// The Amazon Resource Name (ARN) for the journal table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-journaltableconfiguration.html#cfn-s3-bucket-journaltableconfiguration-tablearn
	//
	TableArn *string `field:"optional" json:"tableArn" yaml:"tableArn"`
	// The name of the journal table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-bucket-journaltableconfiguration.html#cfn-s3-bucket-journaltableconfiguration-tablename
	//
	TableName *string `field:"optional" json:"tableName" yaml:"tableName"`
}

