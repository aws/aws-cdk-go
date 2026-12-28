package awswafv2


// Configures cryptocurrency payment settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const cryptoConfigProperty: wafv2.CfnWebACLPropsMixin.CryptoConfigProperty = {
//     paymentNetworks: [{
//       chain: 'chain',
//       prices: [{
//         amount: 'amount',
//         currency: 'currency',
//       }],
//       walletAddress: 'walletAddress',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-cryptoconfig.html
//
type CfnWebACLPropsMixin_CryptoConfigProperty struct {
	// List of payment network configurations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-cryptoconfig.html#cfn-wafv2-webacl-cryptoconfig-paymentnetworks
	//
	PaymentNetworks interface{} `field:"optional" json:"paymentNetworks" yaml:"paymentNetworks"`
}

