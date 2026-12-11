package awsbedrockagentcore


// Stripe configuration output with the restricted key secret ARN.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   stripeConfigurationOutputProperty := &StripeConfigurationOutputProperty{
//   	RestrictedKeyArn: &SecretInfoProperty{
//   		SecretArn: jsii.String("secretArn"),
//   	},
//
//   	// the properties below are optional
//   	PublishableKey: jsii.String("publishableKey"),
//   	RestrictedKeyJsonKey: jsii.String("restrictedKeyJsonKey"),
//   	RestrictedKeySource: jsii.String("restrictedKeySource"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-stripeconfigurationoutput.html
//
type CfnPaymentCredentialProvider_StripeConfigurationOutputProperty struct {
	// Contains information about a secret in AWS Secrets Manager.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-stripeconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-stripeconfigurationoutput-restrictedkeyarn
	//
	RestrictedKeyArn interface{} `field:"required" json:"restrictedKeyArn" yaml:"restrictedKeyArn"`
	// The Stripe publishable key stored on the provider.
	//
	// Only present when one was supplied.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-stripeconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-stripeconfigurationoutput-publishablekey
	//
	PublishableKey *string `field:"optional" json:"publishableKey" yaml:"publishableKey"`
	// The JSON key within the secret that contains the restricted key value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-stripeconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-stripeconfigurationoutput-restrictedkeyjsonkey
	//
	RestrictedKeyJsonKey *string `field:"optional" json:"restrictedKeyJsonKey" yaml:"restrictedKeyJsonKey"`
	// The source of the secret.
	//
	// Use MANAGED for service-managed secrets or EXTERNAL for customer-provided secrets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-stripeconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-stripeconfigurationoutput-restrictedkeysource
	//
	RestrictedKeySource *string `field:"optional" json:"restrictedKeySource" yaml:"restrictedKeySource"`
}

