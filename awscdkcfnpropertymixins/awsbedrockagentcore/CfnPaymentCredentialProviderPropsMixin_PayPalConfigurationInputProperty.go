package awsbedrockagentcore


// PayPal configuration with REST app credentials.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   payPalConfigurationInputProperty := &PayPalConfigurationInputProperty{
//   	ClientId: jsii.String("clientId"),
//   	ClientSecret: jsii.String("clientSecret"),
//   	ClientSecretConfig: &SecretReferenceProperty{
//   		JsonKey: jsii.String("jsonKey"),
//   		SecretId: jsii.String("secretId"),
//   	},
//   	ClientSecretSource: jsii.String("clientSecretSource"),
//   	Environment: jsii.String("environment"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationinput.html
//
type CfnPaymentCredentialProviderPropsMixin_PayPalConfigurationInputProperty struct {
	// The PayPal REST app client ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-paypalconfigurationinput-clientid
	//
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// The PayPal REST app client secret, supplied inline.
	//
	// Mutually exclusive with ClientSecretConfig.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-paypalconfigurationinput-clientsecret
	//
	ClientSecret *string `field:"optional" json:"clientSecret" yaml:"clientSecret"`
	// A reference to a customer-provided secret stored in AWS Secrets Manager.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-paypalconfigurationinput-clientsecretconfig
	//
	ClientSecretConfig interface{} `field:"optional" json:"clientSecretConfig" yaml:"clientSecretConfig"`
	// The source of the secret.
	//
	// Use MANAGED for service-managed secrets or EXTERNAL for customer-provided secrets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-paypalconfigurationinput-clientsecretsource
	//
	ClientSecretSource *string `field:"optional" json:"clientSecretSource" yaml:"clientSecretSource"`
	// The PayPal API environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-paypalconfigurationinput-environment
	//
	Environment *string `field:"optional" json:"environment" yaml:"environment"`
}

