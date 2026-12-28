package awswafv2


// Per-chain price configuration for a connected account.
//
// The deposit address is provisioned by the payments provider and is not specified here.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const connectedAccountChainConfigProperty: wafv2.CfnRuleGroupPropsMixin.ConnectedAccountChainConfigProperty = {
//     chain: 'chain',
//     prices: [{
//       amount: 'amount',
//       currency: 'currency',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-connectedaccountchainconfig.html
//
type CfnRuleGroupPropsMixin_ConnectedAccountChainConfigProperty struct {
	// The blockchain chain to use with a connected account.
	//
	// Connected accounts are mainnet only.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-connectedaccountchainconfig.html#cfn-wafv2-rulegroup-connectedaccountchainconfig-chain
	//
	Chain *string `field:"optional" json:"chain" yaml:"chain"`
	// List of connected-account price configurations.
	//
	// A single price is supported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-connectedaccountchainconfig.html#cfn-wafv2-rulegroup-connectedaccountchainconfig-prices
	//
	Prices interface{} `field:"optional" json:"prices" yaml:"prices"`
}

