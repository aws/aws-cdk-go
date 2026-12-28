package awswafv2


// A connected-account price configuration.
//
// The payment provider rejects amounts below $0.01 and does not support sub-cent amounts.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const connectedAccountPriceProperty: wafv2.CfnRuleGroupPropsMixin.ConnectedAccountPriceProperty = {
//     amount: 'amount',
//     currency: 'currency',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-connectedaccountprice.html
//
type CfnRuleGroupPropsMixin_ConnectedAccountPriceProperty struct {
	// The price amount for a connected account.
	//
	// Whole cents only, from 0.01 up to the payment provider's maximum of 999999.99.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-connectedaccountprice.html#cfn-wafv2-rulegroup-connectedaccountprice-amount
	//
	Amount *string `field:"optional" json:"amount" yaml:"amount"`
	// The cryptocurrency to use for payment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-connectedaccountprice.html#cfn-wafv2-rulegroup-connectedaccountprice-currency
	//
	Currency *string `field:"optional" json:"currency" yaml:"currency"`
}

