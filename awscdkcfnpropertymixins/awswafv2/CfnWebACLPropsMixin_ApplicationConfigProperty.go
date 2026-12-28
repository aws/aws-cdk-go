package awswafv2


// A list of `ApplicationAttribute` s that contains information about the application.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const applicationConfigProperty: wafv2.CfnWebACLPropsMixin.ApplicationConfigProperty = {
//     attributes: [{
//       name: 'name',
//       values: ['values'],
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-applicationconfig.html
//
type CfnWebACLPropsMixin_ApplicationConfigProperty struct {
	// Contains the attribute name and a list of values for that attribute.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-applicationconfig.html#cfn-wafv2-webacl-applicationconfig-attributes
	//
	Attributes interface{} `field:"optional" json:"attributes" yaml:"attributes"`
}

