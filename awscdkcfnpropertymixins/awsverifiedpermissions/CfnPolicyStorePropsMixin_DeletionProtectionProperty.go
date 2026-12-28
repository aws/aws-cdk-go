package awsverifiedpermissions


// Specifies whether the policy store can be deleted.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_verifiedpermissions as verifiedpermissions } from '@aws-cdk/cfn-property-mixins';
//   const deletionProtectionProperty: verifiedpermissions.CfnPolicyStorePropsMixin.DeletionProtectionProperty = {
//     mode: 'mode',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-deletionprotection.html
//
type CfnPolicyStorePropsMixin_DeletionProtectionProperty struct {
	// Specifies whether the policy store can be deleted. If enabled, the policy store can't be deleted.
	//
	// The default state is `DISABLED` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-verifiedpermissions-policystore-deletionprotection.html#cfn-verifiedpermissions-policystore-deletionprotection-mode
	//
	// Default: - "DISABLED".
	//
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
}

