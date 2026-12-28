package awssso


// Specifies the name and path of a customer managed policy.
//
// You must have an IAM policy that matches the name and path in each AWS account where you want to deploy your permission set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sso as sso } from '@aws-cdk/cfn-property-mixins';
//   const customerManagedPolicyReferenceProperty: sso.CfnPermissionSetPropsMixin.CustomerManagedPolicyReferenceProperty = {
//     name: 'name',
//     path: 'path',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sso-permissionset-customermanagedpolicyreference.html
//
type CfnPermissionSetPropsMixin_CustomerManagedPolicyReferenceProperty struct {
	// The name of the IAM policy that you have configured in each account where you want to deploy your permission set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sso-permissionset-customermanagedpolicyreference.html#cfn-sso-permissionset-customermanagedpolicyreference-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The path to the IAM policy that you have configured in each account where you want to deploy your permission set.
	//
	// The default is `/` . For more information, see [Friendly names and paths](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_identifiers.html#identifiers-friendly-names) in the *IAM User Guide* .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sso-permissionset-customermanagedpolicyreference.html#cfn-sso-permissionset-customermanagedpolicyreference-path
	//
	Path *string `field:"optional" json:"path" yaml:"path"`
}

