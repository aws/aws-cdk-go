package awsbedrockagentcore


// Provider configuration input containing secrets for creation/update.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   paymentProviderConfigurationInputProperty := &PaymentProviderConfigurationInputProperty{
//   	AmazonPayConfiguration: &AmazonPayConfigurationInputProperty{
//   		AmazonPayRegion: jsii.String("amazonPayRegion"),
//   		Environment: jsii.String("environment"),
//   		MerchantId: jsii.String("merchantId"),
//   		StoreId: jsii.String("storeId"),
//
//   		// the properties below are optional
//   		AuthorizationToken: jsii.String("authorizationToken"),
//   		AuthorizationTokenConfig: &SecretReferenceProperty{
//   			JsonKey: jsii.String("jsonKey"),
//   			SecretId: jsii.String("secretId"),
//   		},
//   		AuthorizationTokenSource: jsii.String("authorizationTokenSource"),
//   	},
//   	CoinbaseCdpConfiguration: &CoinbaseCdpConfigurationInputProperty{
//   		ApiKeyId: jsii.String("apiKeyId"),
//
//   		// the properties below are optional
//   		ApiKeySecret: jsii.String("apiKeySecret"),
//   		ApiKeySecretConfig: &SecretReferenceProperty{
//   			JsonKey: jsii.String("jsonKey"),
//   			SecretId: jsii.String("secretId"),
//   		},
//   		ApiKeySecretSource: jsii.String("apiKeySecretSource"),
//   		WalletSecret: jsii.String("walletSecret"),
//   		WalletSecretConfig: &SecretReferenceProperty{
//   			JsonKey: jsii.String("jsonKey"),
//   			SecretId: jsii.String("secretId"),
//   		},
//   		WalletSecretSource: jsii.String("walletSecretSource"),
//   	},
//   	PayPalConfiguration: &PayPalConfigurationInputProperty{
//   		ClientId: jsii.String("clientId"),
//   		Environment: jsii.String("environment"),
//
//   		// the properties below are optional
//   		ClientSecret: jsii.String("clientSecret"),
//   		ClientSecretConfig: &SecretReferenceProperty{
//   			JsonKey: jsii.String("jsonKey"),
//   			SecretId: jsii.String("secretId"),
//   		},
//   		ClientSecretSource: jsii.String("clientSecretSource"),
//   	},
//   	StripeConfiguration: &StripeConfigurationInputProperty{
//   		PublishableKey: jsii.String("publishableKey"),
//   		RestrictedKey: jsii.String("restrictedKey"),
//   		RestrictedKeyConfig: &SecretReferenceProperty{
//   			JsonKey: jsii.String("jsonKey"),
//   			SecretId: jsii.String("secretId"),
//   		},
//   		RestrictedKeySource: jsii.String("restrictedKeySource"),
//   	},
//   	StripePrivyConfiguration: &StripePrivyConfigurationInputProperty{
//   		AppId: jsii.String("appId"),
//   		AuthorizationId: jsii.String("authorizationId"),
//
//   		// the properties below are optional
//   		AppSecret: jsii.String("appSecret"),
//   		AppSecretConfig: &SecretReferenceProperty{
//   			JsonKey: jsii.String("jsonKey"),
//   			SecretId: jsii.String("secretId"),
//   		},
//   		AppSecretSource: jsii.String("appSecretSource"),
//   		AuthorizationPrivateKey: jsii.String("authorizationPrivateKey"),
//   		AuthorizationPrivateKeyConfig: &SecretReferenceProperty{
//   			JsonKey: jsii.String("jsonKey"),
//   			SecretId: jsii.String("secretId"),
//   		},
//   		AuthorizationPrivateKeySource: jsii.String("authorizationPrivateKeySource"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationinput.html
//
type CfnPaymentCredentialProvider_PaymentProviderConfigurationInputProperty struct {
	// Amazon Pay configuration with merchant identifiers and a delegated authorization token.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationinput-amazonpayconfiguration
	//
	AmazonPayConfiguration interface{} `field:"optional" json:"amazonPayConfiguration" yaml:"amazonPayConfiguration"`
	// Coinbase CDP configuration with API credentials.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationinput-coinbasecdpconfiguration
	//
	CoinbaseCdpConfiguration interface{} `field:"optional" json:"coinbaseCdpConfiguration" yaml:"coinbaseCdpConfiguration"`
	// PayPal configuration with REST app credentials.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationinput-paypalconfiguration
	//
	PayPalConfiguration interface{} `field:"optional" json:"payPalConfiguration" yaml:"payPalConfiguration"`
	// Stripe configuration with a restricted key, supplied inline (MANAGED) or as a Secrets Manager reference (EXTERNAL).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationinput-stripeconfiguration
	//
	StripeConfiguration interface{} `field:"optional" json:"stripeConfiguration" yaml:"stripeConfiguration"`
	// Stripe Privy configuration with credentials.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-paymentproviderconfigurationinput-stripeprivyconfiguration
	//
	StripePrivyConfiguration interface{} `field:"optional" json:"stripePrivyConfiguration" yaml:"stripePrivyConfiguration"`
}

