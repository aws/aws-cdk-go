package awsverifiedpermissions


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_verifiedpermissions as verifiedpermissions } from '@aws-cdk/cfn-property-mixins';
//
//   declare const default_: any;
//   const encryptionStateProperty: verifiedpermissions.CfnPolicyStorePropsMixin.EncryptionStateProperty = {
//     default: default_,
//     kmsEncryptionState: {
//       encryptionContext: {
//         encryptionContextKey: 'encryptionContext',
//       },
//       key: 'key',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-encryptionstate.html
//
type CfnPolicyStorePropsMixin_EncryptionStateProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-encryptionstate.html#cfn-verifiedpermissions-policystore-encryptionstate-default
	//
	Default interface{} `field:"optional" json:"default" yaml:"default"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-encryptionstate.html#cfn-verifiedpermissions-policystore-encryptionstate-kmsencryptionstate
	//
	KmsEncryptionState interface{} `field:"optional" json:"kmsEncryptionState" yaml:"kmsEncryptionState"`
}

