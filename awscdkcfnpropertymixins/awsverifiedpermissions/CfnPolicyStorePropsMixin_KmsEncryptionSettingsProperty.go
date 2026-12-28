package awsverifiedpermissions


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_verifiedpermissions as verifiedpermissions } from '@aws-cdk/cfn-property-mixins';
//   const kmsEncryptionSettingsProperty: verifiedpermissions.CfnPolicyStorePropsMixin.KmsEncryptionSettingsProperty = {
//     encryptionContext: {
//       encryptionContextKey: 'encryptionContext',
//     },
//     key: 'key',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-kmsencryptionsettings.html
//
type CfnPolicyStorePropsMixin_KmsEncryptionSettingsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-kmsencryptionsettings.html#cfn-verifiedpermissions-policystore-kmsencryptionsettings-encryptioncontext
	//
	EncryptionContext interface{} `field:"optional" json:"encryptionContext" yaml:"encryptionContext"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-kmsencryptionsettings.html#cfn-verifiedpermissions-policystore-kmsencryptionsettings-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
}

