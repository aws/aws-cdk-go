package awsbedrockagentcore


// PayPal configuration output with the client secret ARN.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   payPalConfigurationOutputProperty := &PayPalConfigurationOutputProperty{
//   	ClientId: jsii.String("clientId"),
//   	ClientSecretArn: &SecretInfoProperty{
//   		SecretArn: jsii.String("secretArn"),
//   	},
//   	Environment: jsii.String("environment"),
//
//   	// the properties below are optional
//   	ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   	ClientSecretSource: jsii.String("clientSecretSource"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationoutput.html
//
type CfnPaymentCredentialProvider_PayPalConfigurationOutputProperty struct {
	// The PayPal REST app client ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-paypalconfigurationoutput-clientid
	//
	ClientId *string `field:"required" json:"clientId" yaml:"clientId"`
	// Contains information about a secret in AWS Secrets Manager.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-paypalconfigurationoutput-clientsecretarn
	//
	ClientSecretArn interface{} `field:"required" json:"clientSecretArn" yaml:"clientSecretArn"`
	// The PayPal API environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-paypalconfigurationoutput-environment
	//
	Environment *string `field:"required" json:"environment" yaml:"environment"`
	// The JSON key within the secret that contains the client secret value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-paypalconfigurationoutput-clientsecretjsonkey
	//
	ClientSecretJsonKey *string `field:"optional" json:"clientSecretJsonKey" yaml:"clientSecretJsonKey"`
	// The source of the secret.
	//
	// Use MANAGED for service-managed secrets or EXTERNAL for customer-provided secrets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-paypalconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-paypalconfigurationoutput-clientsecretsource
	//
	ClientSecretSource *string `field:"optional" json:"clientSecretSource" yaml:"clientSecretSource"`
}

