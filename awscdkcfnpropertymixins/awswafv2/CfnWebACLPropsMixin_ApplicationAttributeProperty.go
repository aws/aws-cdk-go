package awswafv2


// Application details defined during the web ACL creation process.
//
// Application attributes help AWS WAF give recommendations for protection packs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const applicationAttributeProperty: wafv2.CfnWebACLPropsMixin.ApplicationAttributeProperty = {
//     name: 'name',
//     values: ['values'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-applicationattribute.html
//
type CfnWebACLPropsMixin_ApplicationAttributeProperty struct {
	// Specifies the attribute name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-applicationattribute.html#cfn-wafv2-webacl-applicationattribute-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Specifies the attribute value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-applicationattribute.html#cfn-wafv2-webacl-applicationattribute-values
	//
	Values *[]*string `field:"optional" json:"values" yaml:"values"`
}

