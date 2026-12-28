package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const identitySAMPTProperty: sam.CfnFunctionPropsMixin.IdentitySAMPTProperty = {
//     identityName: 'identityName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-identitysampt.html
//
type CfnFunctionPropsMixin_IdentitySAMPTProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-identitysampt.html#cfn-serverless-function-identitysampt-identityname
	//
	IdentityName *string `field:"optional" json:"identityName" yaml:"identityName"`
}

