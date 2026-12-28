package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const domainSAMPTProperty: sam.CfnFunctionPropsMixin.DomainSAMPTProperty = {
//     domainName: 'domainName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-domainsampt.html
//
type CfnFunctionPropsMixin_DomainSAMPTProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-domainsampt.html#cfn-serverless-function-domainsampt-domainname
	//
	DomainName *string `field:"optional" json:"domainName" yaml:"domainName"`
}

