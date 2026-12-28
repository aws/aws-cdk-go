package awstranslate


// The encryption key used to encrypt this object.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_translate as translate } from '@aws-cdk/cfn-property-mixins';
//   const encryptionKeyProperty: translate.CfnParallelDataPropsMixin.EncryptionKeyProperty = {
//     id: 'id',
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-translate-paralleldata-encryptionkey.html
//
type CfnParallelDataPropsMixin_EncryptionKeyProperty struct {
	// The Amazon Resource Name (ARN) of the encryption key.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-translate-paralleldata-encryptionkey.html#cfn-translate-paralleldata-encryptionkey-id
	//
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The type of encryption key.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-translate-paralleldata-encryptionkey.html#cfn-translate-paralleldata-encryptionkey-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

