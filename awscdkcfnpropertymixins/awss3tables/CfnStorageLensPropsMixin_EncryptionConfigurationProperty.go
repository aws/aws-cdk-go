package awss3tables


// Specifies encryption settings for an export destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3tables as s3tables } from '@aws-cdk/cfn-property-mixins';
//   const encryptionConfigurationProperty: s3tables.CfnStorageLensPropsMixin.EncryptionConfigurationProperty = {
//     kmsKeyArn: 'kmsKeyArn',
//     sseAlgorithm: 'sseAlgorithm',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-encryptionconfiguration.html
//
type CfnStorageLensPropsMixin_EncryptionConfigurationProperty struct {
	// ARN of the KMS key to use for encryption.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-encryptionconfiguration.html#cfn-s3tables-storagelens-encryptionconfiguration-kmskeyarn
	//
	KmsKeyArn *string `field:"optional" json:"kmsKeyArn" yaml:"kmsKeyArn"`
	// Server-side encryption algorithm.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-encryptionconfiguration.html#cfn-s3tables-storagelens-encryptionconfiguration-ssealgorithm
	//
	SseAlgorithm *string `field:"optional" json:"sseAlgorithm" yaml:"sseAlgorithm"`
}

