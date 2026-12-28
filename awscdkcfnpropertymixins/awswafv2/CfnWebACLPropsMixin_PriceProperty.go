package awswafv2


// A price configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const priceProperty: wafv2.CfnWebACLPropsMixin.PriceProperty = {
//     amount: 'amount',
//     currency: 'currency',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-price.html
//
type CfnWebACLPropsMixin_PriceProperty struct {
	// The price amount.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-price.html#cfn-wafv2-webacl-price-amount
	//
	Amount *string `field:"optional" json:"amount" yaml:"amount"`
	// The cryptocurrency to use for payment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-price.html#cfn-wafv2-webacl-price-currency
	//
	Currency *string `field:"optional" json:"currency" yaml:"currency"`
}

