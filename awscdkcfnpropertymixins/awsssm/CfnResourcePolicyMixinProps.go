package awsssm


// Properties for CfnResourcePolicyPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssm as ssm } from '@aws-cdk/cfn-property-mixins';
//
//   declare const policy: any;
//   const cfnResourcePolicyMixinProps: ssm.CfnResourcePolicyMixinProps = {
//     policy: policy,
//     resourceArn: 'resourceArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-resourcepolicy.html
//
type CfnResourcePolicyMixinProps struct {
	// A policy you want to associate with a resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-resourcepolicy.html#cfn-ssm-resourcepolicy-policy
	//
	Policy interface{} `field:"optional" json:"policy" yaml:"policy"`
	// The Amazon Resource Name (ARN) of the resource to which you want to attach a policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-resourcepolicy.html#cfn-ssm-resourcepolicy-resourcearn
	//
	ResourceArn *string `field:"optional" json:"resourceArn" yaml:"resourceArn"`
}

