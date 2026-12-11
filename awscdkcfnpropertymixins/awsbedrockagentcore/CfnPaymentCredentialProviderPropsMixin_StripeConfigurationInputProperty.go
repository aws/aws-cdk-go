package awsbedrockagentcore


// Stripe configuration with a restricted key, supplied inline (MANAGED) or as a Secrets Manager reference (EXTERNAL).
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   stripeConfigurationInputProperty := &StripeConfigurationInputProperty{
//   	PublishableKey: jsii.String("publishableKey"),
//   	RestrictedKey: jsii.String("restrictedKey"),
//   	RestrictedKeyConfig: &SecretReferenceProperty{
//   		JsonKey: jsii.String("jsonKey"),
//   		SecretId: jsii.String("secretId"),
//   	},
//   	RestrictedKeySource: jsii.String("restrictedKeySource"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-stripeconfigurationinput.html
//
type CfnPaymentCredentialProviderPropsMixin_StripeConfigurationInputProperty struct {
	// The Stripe publishable key (pk_live_* or pk_test_*).
	//
	// Its mode must match the restricted key's.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-stripeconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-stripeconfigurationinput-publishablekey
	//
	PublishableKey *string `field:"optional" json:"publishableKey" yaml:"publishableKey"`
	// The Stripe restricted key (rk_live_* or rk_test_*), supplied inline.
	//
	// Mutually exclusive with RestrictedKeyConfig.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-stripeconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-stripeconfigurationinput-restrictedkey
	//
	RestrictedKey *string `field:"optional" json:"restrictedKey" yaml:"restrictedKey"`
	// A reference to a customer-provided secret stored in AWS Secrets Manager.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-stripeconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-stripeconfigurationinput-restrictedkeyconfig
	//
	RestrictedKeyConfig interface{} `field:"optional" json:"restrictedKeyConfig" yaml:"restrictedKeyConfig"`
	// The source of the secret.
	//
	// Use MANAGED for service-managed secrets or EXTERNAL for customer-provided secrets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-stripeconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-stripeconfigurationinput-restrictedkeysource
	//
	RestrictedKeySource *string `field:"optional" json:"restrictedKeySource" yaml:"restrictedKeySource"`
}

