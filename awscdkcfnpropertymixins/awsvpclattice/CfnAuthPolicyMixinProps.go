package awsvpclattice


// Properties for CfnAuthPolicyPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_vpclattice as vpclattice } from '@aws-cdk/cfn-property-mixins';
//
//   declare const policy: any;
//   const cfnAuthPolicyMixinProps: vpclattice.CfnAuthPolicyMixinProps = {
//     policy: policy,
//     resourceIdentifier: 'resourceIdentifier',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-vpclattice-authpolicy.html
//
type CfnAuthPolicyMixinProps struct {
	// The auth policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-vpclattice-authpolicy.html#cfn-vpclattice-authpolicy-policy
	//
	Policy interface{} `field:"optional" json:"policy" yaml:"policy"`
	// The ID or ARN of the service network or service for which the policy is created.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-vpclattice-authpolicy.html#cfn-vpclattice-authpolicy-resourceidentifier
	//
	ResourceIdentifier *string `field:"optional" json:"resourceIdentifier" yaml:"resourceIdentifier"`
}

