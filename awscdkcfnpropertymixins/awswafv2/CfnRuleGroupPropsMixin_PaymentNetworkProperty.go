package awswafv2


// Configuration for a single payment network.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const paymentNetworkProperty: wafv2.CfnRuleGroupPropsMixin.PaymentNetworkProperty = {
//     chain: 'chain',
//     prices: [{
//       amount: 'amount',
//       currency: 'currency',
//     }],
//     walletAddress: 'walletAddress',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-paymentnetwork.html
//
type CfnRuleGroupPropsMixin_PaymentNetworkProperty struct {
	// The blockchain chain to use.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-paymentnetwork.html#cfn-wafv2-rulegroup-paymentnetwork-chain
	//
	Chain *string `field:"optional" json:"chain" yaml:"chain"`
	// List of price configurations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-paymentnetwork.html#cfn-wafv2-rulegroup-paymentnetwork-prices
	//
	Prices interface{} `field:"optional" json:"prices" yaml:"prices"`
	// The wallet address for receiving payments.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-paymentnetwork.html#cfn-wafv2-rulegroup-paymentnetwork-walletaddress
	//
	WalletAddress *string `field:"optional" json:"walletAddress" yaml:"walletAddress"`
}

