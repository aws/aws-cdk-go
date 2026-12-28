package awsverifiedpermissions


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_verifiedpermissions as verifiedpermissions } from '@aws-cdk/cfn-property-mixins';
//   const kmsEncryptionStateProperty: verifiedpermissions.CfnPolicyStorePropsMixin.KmsEncryptionStateProperty = {
//     encryptionContext: {
//       encryptionContextKey: 'encryptionContext',
//     },
//     key: 'key',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-kmsencryptionstate.html
//
type CfnPolicyStorePropsMixin_KmsEncryptionStateProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-kmsencryptionstate.html#cfn-verifiedpermissions-policystore-kmsencryptionstate-encryptioncontext
	//
	EncryptionContext interface{} `field:"optional" json:"encryptionContext" yaml:"encryptionContext"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-kmsencryptionstate.html#cfn-verifiedpermissions-policystore-kmsencryptionstate-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
}

