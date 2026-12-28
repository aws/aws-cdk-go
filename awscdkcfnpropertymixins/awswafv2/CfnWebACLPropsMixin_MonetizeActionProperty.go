package awswafv2


// Monetize action for rules.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const monetizeActionProperty: wafv2.CfnWebACLPropsMixin.MonetizeActionProperty = {
//     priceMultiplier: 'priceMultiplier',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-monetizeaction.html
//
type CfnWebACLPropsMixin_MonetizeActionProperty struct {
	// The price multiplier for the monetize action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-monetizeaction.html#cfn-wafv2-webacl-monetizeaction-pricemultiplier
	//
	PriceMultiplier *string `field:"optional" json:"priceMultiplier" yaml:"priceMultiplier"`
}

