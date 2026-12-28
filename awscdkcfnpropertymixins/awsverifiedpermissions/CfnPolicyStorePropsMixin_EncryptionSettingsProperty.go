package awsverifiedpermissions


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_verifiedpermissions as verifiedpermissions } from '@aws-cdk/cfn-property-mixins';
//
//   declare const default_: any;
//   const encryptionSettingsProperty: verifiedpermissions.CfnPolicyStorePropsMixin.EncryptionSettingsProperty = {
//     default: default_,
//     kmsEncryptionSettings: {
//       encryptionContext: {
//         encryptionContextKey: 'encryptionContext',
//       },
//       key: 'key',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-encryptionsettings.html
//
type CfnPolicyStorePropsMixin_EncryptionSettingsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-encryptionsettings.html#cfn-verifiedpermissions-policystore-encryptionsettings-default
	//
	Default interface{} `field:"optional" json:"default" yaml:"default"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-encryptionsettings.html#cfn-verifiedpermissions-policystore-encryptionsettings-kmsencryptionsettings
	//
	KmsEncryptionSettings interface{} `field:"optional" json:"kmsEncryptionSettings" yaml:"kmsEncryptionSettings"`
}

