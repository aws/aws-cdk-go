package awsbedrockagentcore


// Provider configuration output containing secret ARNs (no raw secrets).
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   paymentProviderConfigurationOutputProperty := &PaymentProviderConfigurationOutputProperty{
//   	AmazonPayConfiguration: &AmazonPayConfigurationOutputProperty{
//   		AuthorizationTokenArn: &SecretInfoProperty{
//   			SecretArn: jsii.String("secretArn"),
//   		},
//   		Environment: jsii.String("environment"),
//   		MerchantId: jsii.String("merchantId"),
//   		StoreId: jsii.String("storeId"),
//
//   		// the properties below are optional
//   		AmazonPayRegion: jsii.String("amazonPayRegion"),
//   		AuthorizationTokenJsonKey: jsii.String("authorizationTokenJsonKey"),
//   		AuthorizationTokenSource: jsii.String("authorizationTokenSource"),
//   	},
//   	CoinbaseCdpConfiguration: &CoinbaseCdpConfigurationOutputProperty{
//   		ApiKeyId: jsii.String("apiKeyId"),
//   		ApiKeySecretArn: &SecretInfoProperty{
//   			SecretArn: jsii.String("secretArn"),
//   		},
//
//   		// the properties below are optional
//   		ApiKeySecretJsonKey: jsii.String("apiKeySecretJsonKey"),
//   		ApiKeySecretSource: jsii.String("apiKeySecretSource"),
//   		WalletSecretArn: &SecretInfoProperty{
//   			SecretArn: jsii.String("secretArn"),
//   		},
//   		WalletSecretJsonKey: jsii.String("walletSecretJsonKey"),
//   		WalletSecretSource: jsii.String("walletSecretSource"),
//   	},
//   	PayPalConfiguration: &PayPalConfigurationOutputProperty{
//   		ClientId: jsii.String("clientId"),
//   		ClientSecretArn: &SecretInfoProperty{
//   			SecretArn: jsii.String("secretArn"),
//   		},
//   		Environment: jsii.String("environment"),
//
//   		// the properties below are optional
//   		ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   		ClientSecretSource: jsii.String("clientSecretSource"),
//   	},
//   	StripeConfiguration: &StripeConfigurationOutputProperty{
//   		RestrictedKeyArn: &SecretInfoProperty{
//   			SecretArn: jsii.String("secretArn"),
//   		},
//
//   		// the properties below are optional
//   		PublishableKey: jsii.String("publishableKey"),
//   		RestrictedKeyJsonKey: jsii.String("restrictedKeyJsonKey"),
//   		RestrictedKeySource: jsii.String("restrictedKeySource"),
//   	},
//   	StripePrivyConfiguration: &StripePrivyConfigurationOutputProperty{
//   		AppId: jsii.String("appId"),
//   		AppSecretArn: &SecretInfoProperty{
//   			SecretArn: jsii.String("secretArn"),
//   		},
//   		AuthorizationId: jsii.String("authorizationId"),
//   		AuthorizationPrivateKeyArn: &SecretInfoProperty{
//   			SecretArn: jsii.String("secretArn"),
//   		},
//
//   		// the properties below are optional
//   		AppSecretJsonKey: jsii.String("appSecretJsonKey"),
//   		AppSecretSource: jsii.String("appSecretSource"),
//   		AuthorizationPrivateKeyJsonKey: jsii.String("authorizationPrivateKeyJsonKey"),
//   		AuthorizationPrivateKeySource: jsii.String("authorizationPrivateKeySource"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationoutput.html
//
type CfnPaymentCredentialProvider_PaymentProviderConfigurationOutputProperty struct {
	// Amazon Pay configuration output with the authorization token secret ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationoutput-amazonpayconfiguration
	//
	AmazonPayConfiguration interface{} `field:"optional" json:"amazonPayConfiguration" yaml:"amazonPayConfiguration"`
	// Coinbase CDP configuration output with secret ARNs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationoutput-coinbasecdpconfiguration
	//
	CoinbaseCdpConfiguration interface{} `field:"optional" json:"coinbaseCdpConfiguration" yaml:"coinbaseCdpConfiguration"`
	// PayPal configuration output with the client secret ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationoutput-paypalconfiguration
	//
	PayPalConfiguration interface{} `field:"optional" json:"payPalConfiguration" yaml:"payPalConfiguration"`
	// Stripe configuration output with the restricted key secret ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationoutput-stripeconfiguration
	//
	StripeConfiguration interface{} `field:"optional" json:"stripeConfiguration" yaml:"stripeConfiguration"`
	// Stripe Privy configuration output with secret ARNs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationoutput-stripeprivyconfiguration
	//
	StripePrivyConfiguration interface{} `field:"optional" json:"stripePrivyConfiguration" yaml:"stripePrivyConfiguration"`
}

