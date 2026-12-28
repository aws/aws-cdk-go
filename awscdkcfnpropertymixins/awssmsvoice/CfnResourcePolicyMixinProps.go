package awssmsvoice


// Properties for CfnResourcePolicyPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_smsvoice as smsvoice } from '@aws-cdk/cfn-property-mixins';
//
//   declare const policyDocument: any;
//   const cfnResourcePolicyMixinProps: smsvoice.CfnResourcePolicyMixinProps = {
//     policyDocument: policyDocument,
//     resourceArn: 'resourceArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-smsvoice-resourcepolicy.html
//
type CfnResourcePolicyMixinProps struct {
	// The JSON formatted resource-based policy to attach.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-smsvoice-resourcepolicy.html#cfn-smsvoice-resourcepolicy-policydocument
	//
	PolicyDocument interface{} `field:"optional" json:"policyDocument" yaml:"policyDocument"`
	// The Amazon Resource Name (ARN) of the End User Messaging  resource attached to the resource-based policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-smsvoice-resourcepolicy.html#cfn-smsvoice-resourcepolicy-resourcearn
	//
	ResourceArn *string `field:"optional" json:"resourceArn" yaml:"resourceArn"`
}

