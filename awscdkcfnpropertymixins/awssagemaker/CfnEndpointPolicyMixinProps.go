package awssagemaker


// Properties for CfnEndpointPolicyPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//
//   declare const policyDocument: any;
//   const cfnEndpointPolicyMixinProps: sagemaker.CfnEndpointPolicyMixinProps = {
//     endpointArn: 'endpointArn',
//     policyDocument: policyDocument,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointpolicy.html
//
type CfnEndpointPolicyMixinProps struct {
	// The Amazon Resource Name (ARN) of the endpoint the policy is attached to.
	//
	// The endpoint must be in the same account and Region as the stack.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointpolicy.html#cfn-sagemaker-endpointpolicy-endpointarn
	//
	EndpointArn *string `field:"optional" json:"endpointArn" yaml:"endpointArn"`
	// The resource policy document, as a JSON object.
	//
	// The service returns the document in its canonical form, so specify principals as full ARNs (for example arn:aws:iam::111122223333:root) and keep the form the service returns, to avoid drift.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-endpointpolicy.html#cfn-sagemaker-endpointpolicy-policydocument
	//
	PolicyDocument interface{} `field:"optional" json:"policyDocument" yaml:"policyDocument"`
}

