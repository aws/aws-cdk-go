package awswafv2


// Text Transformation applied before parsing the query string.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const preParseTextTransformationProperty: wafv2.CfnWebACLPropsMixin.PreParseTextTransformationProperty = {
//     priority: 123,
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-preparsetexttransformation.html
//
type CfnWebACLPropsMixin_PreParseTextTransformationProperty struct {
	// Priority of PreParseTextTransformation being applied.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-preparsetexttransformation.html#cfn-wafv2-webacl-preparsetexttransformation-priority
	//
	Priority *float64 `field:"optional" json:"priority" yaml:"priority"`
	// Type of pre-parse text transformation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-preparsetexttransformation.html#cfn-wafv2-webacl-preparsetexttransformation-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

