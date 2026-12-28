package awsmsk


// The data-volume encryption details.
//
// You can't update encryption at rest settings for existing clusters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_msk as msk } from '@aws-cdk/cfn-property-mixins';
//   const encryptionAtRestProperty: msk.CfnClusterPropsMixin.EncryptionAtRestProperty = {
//     dataVolumeKmsKeyId: 'dataVolumeKmsKeyId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-encryptionatrest.html
//
type CfnClusterPropsMixin_EncryptionAtRestProperty struct {
	// The ARN of the Amazon KMS key for encrypting data at rest.
	//
	// If you don't specify a KMS key, MSK creates one for you and uses it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-msk-cluster-encryptionatrest.html#cfn-msk-cluster-encryptionatrest-datavolumekmskeyid
	//
	DataVolumeKmsKeyId interface{} `field:"optional" json:"dataVolumeKmsKeyId" yaml:"dataVolumeKmsKeyId"`
}

