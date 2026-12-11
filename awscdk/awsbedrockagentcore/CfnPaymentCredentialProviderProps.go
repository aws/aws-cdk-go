package awsbedrockagentcore

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnPaymentCredentialProvider`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnPaymentCredentialProviderProps := &CfnPaymentCredentialProviderProps{
//   	CredentialProviderVendor: jsii.String("credentialProviderVendor"),
//   	Name: jsii.String("name"),
//
//   	// the properties below are optional
//   	ProviderConfigurationInput: &PaymentProviderConfigurationInputProperty{
//   		AmazonPayConfiguration: &AmazonPayConfigurationInputProperty{
//   			AmazonPayRegion: jsii.String("amazonPayRegion"),
//   			Environment: jsii.String("environment"),
//   			MerchantId: jsii.String("merchantId"),
//   			StoreId: jsii.String("storeId"),
//
//   			// the properties below are optional
//   			AuthorizationToken: jsii.String("authorizationToken"),
//   			AuthorizationTokenConfig: &SecretReferenceProperty{
//   				JsonKey: jsii.String("jsonKey"),
//   				SecretId: jsii.String("secretId"),
//   			},
//   			AuthorizationTokenSource: jsii.String("authorizationTokenSource"),
//   		},
//   		CoinbaseCdpConfiguration: &CoinbaseCdpConfigurationInputProperty{
//   			ApiKeyId: jsii.String("apiKeyId"),
//
//   			// the properties below are optional
//   			ApiKeySecret: jsii.String("apiKeySecret"),
//   			ApiKeySecretConfig: &SecretReferenceProperty{
//   				JsonKey: jsii.String("jsonKey"),
//   				SecretId: jsii.String("secretId"),
//   			},
//   			ApiKeySecretSource: jsii.String("apiKeySecretSource"),
//   			WalletSecret: jsii.String("walletSecret"),
//   			WalletSecretConfig: &SecretReferenceProperty{
//   				JsonKey: jsii.String("jsonKey"),
//   				SecretId: jsii.String("secretId"),
//   			},
//   			WalletSecretSource: jsii.String("walletSecretSource"),
//   		},
//   		PayPalConfiguration: &PayPalConfigurationInputProperty{
//   			ClientId: jsii.String("clientId"),
//   			Environment: jsii.String("environment"),
//
//   			// the properties below are optional
//   			ClientSecret: jsii.String("clientSecret"),
//   			ClientSecretConfig: &SecretReferenceProperty{
//   				JsonKey: jsii.String("jsonKey"),
//   				SecretId: jsii.String("secretId"),
//   			},
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   		StripeConfiguration: &StripeConfigurationInputProperty{
//   			PublishableKey: jsii.String("publishableKey"),
//   			RestrictedKey: jsii.String("restrictedKey"),
//   			RestrictedKeyConfig: &SecretReferenceProperty{
//   				JsonKey: jsii.String("jsonKey"),
//   				SecretId: jsii.String("secretId"),
//   			},
//   			RestrictedKeySource: jsii.String("restrictedKeySource"),
//   		},
//   		StripePrivyConfiguration: &StripePrivyConfigurationInputProperty{
//   			AppId: jsii.String("appId"),
//   			AuthorizationId: jsii.String("authorizationId"),
//
//   			// the properties below are optional
//   			AppSecret: jsii.String("appSecret"),
//   			AppSecretConfig: &SecretReferenceProperty{
//   				JsonKey: jsii.String("jsonKey"),
//   				SecretId: jsii.String("secretId"),
//   			},
//   			AppSecretSource: jsii.String("appSecretSource"),
//   			AuthorizationPrivateKey: jsii.String("authorizationPrivateKey"),
//   			AuthorizationPrivateKeyConfig: &SecretReferenceProperty{
//   				JsonKey: jsii.String("jsonKey"),
//   				SecretId: jsii.String("secretId"),
//   			},
//   			AuthorizationPrivateKeySource: jsii.String("authorizationPrivateKeySource"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-paymentcredentialprovider.html
//
type CfnPaymentCredentialProviderProps struct {
	// Supported vendor types for payment providers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-paymentcredentialprovider.html#cfn-bedrockagentcore-paymentcredentialprovider-credentialprovidervendor
	//
	CredentialProviderVendor *string `field:"required" json:"credentialProviderVendor" yaml:"credentialProviderVendor"`
	// Unique name for the payment credential provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-paymentcredentialprovider.html#cfn-bedrockagentcore-paymentcredentialprovider-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// Provider configuration input containing secrets for creation/update.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-paymentcredentialprovider.html#cfn-bedrockagentcore-paymentcredentialprovider-providerconfigurationinput
	//
	ProviderConfigurationInput interface{} `field:"optional" json:"providerConfigurationInput" yaml:"providerConfigurationInput"`
	// Tags for the payment credential provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-paymentcredentialprovider.html#cfn-bedrockagentcore-paymentcredentialprovider-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

