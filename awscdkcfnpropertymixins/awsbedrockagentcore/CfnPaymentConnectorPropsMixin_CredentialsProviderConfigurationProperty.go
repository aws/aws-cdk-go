package awsbedrockagentcore


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   credentialsProviderConfigurationProperty := &CredentialsProviderConfigurationProperty{
//   	AmazonPay: &PaymentCredentialProviderConfigurationProperty{
//   		CredentialProviderArn: jsii.String("credentialProviderArn"),
//   	},
//   	CoinbaseCdp: &PaymentCredentialProviderConfigurationProperty{
//   		CredentialProviderArn: jsii.String("credentialProviderArn"),
//   	},
//   	PayPal: &PaymentCredentialProviderConfigurationProperty{
//   		CredentialProviderArn: jsii.String("credentialProviderArn"),
//   	},
//   	Stripe: &PaymentCredentialProviderConfigurationProperty{
//   		CredentialProviderArn: jsii.String("credentialProviderArn"),
//   	},
//   	StripePrivy: &PaymentCredentialProviderConfigurationProperty{
//   		CredentialProviderArn: jsii.String("credentialProviderArn"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentconnector-credentialsproviderconfiguration.html
//
type CfnPaymentConnectorPropsMixin_CredentialsProviderConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentconnector-credentialsproviderconfiguration.html#cfn-bedrockagentcore-paymentconnector-credentialsproviderconfiguration-amazonpay
	//
	AmazonPay interface{} `field:"optional" json:"amazonPay" yaml:"amazonPay"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentconnector-credentialsproviderconfiguration.html#cfn-bedrockagentcore-paymentconnector-credentialsproviderconfiguration-coinbasecdp
	//
	CoinbaseCdp interface{} `field:"optional" json:"coinbaseCdp" yaml:"coinbaseCdp"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentconnector-credentialsproviderconfiguration.html#cfn-bedrockagentcore-paymentconnector-credentialsproviderconfiguration-paypal
	//
	PayPal interface{} `field:"optional" json:"payPal" yaml:"payPal"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentconnector-credentialsproviderconfiguration.html#cfn-bedrockagentcore-paymentconnector-credentialsproviderconfiguration-stripe
	//
	Stripe interface{} `field:"optional" json:"stripe" yaml:"stripe"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentconnector-credentialsproviderconfiguration.html#cfn-bedrockagentcore-paymentconnector-credentialsproviderconfiguration-stripeprivy
	//
	StripePrivy interface{} `field:"optional" json:"stripePrivy" yaml:"stripePrivy"`
}

