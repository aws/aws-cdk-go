package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   const hooksProperty: sam.CfnFunctionPropsMixin.HooksProperty = {
//     postTraffic: 'postTraffic',
//     preTraffic: 'preTraffic',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-hooks.html
//
type CfnFunctionPropsMixin_HooksProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-hooks.html#cfn-serverless-function-hooks-posttraffic
	//
	PostTraffic *string `field:"optional" json:"postTraffic" yaml:"postTraffic"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-hooks.html#cfn-serverless-function-hooks-pretraffic
	//
	PreTraffic *string `field:"optional" json:"preTraffic" yaml:"preTraffic"`
}

