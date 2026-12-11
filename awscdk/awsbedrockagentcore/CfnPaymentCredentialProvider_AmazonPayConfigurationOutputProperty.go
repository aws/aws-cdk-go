package awsbedrockagentcore


// Amazon Pay configuration output with the authorization token secret ARN.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   amazonPayConfigurationOutputProperty := &AmazonPayConfigurationOutputProperty{
//   	AuthorizationTokenArn: &SecretInfoProperty{
//   		SecretArn: jsii.String("secretArn"),
//   	},
//   	Environment: jsii.String("environment"),
//   	MerchantId: jsii.String("merchantId"),
//   	StoreId: jsii.String("storeId"),
//
//   	// the properties below are optional
//   	AmazonPayRegion: jsii.String("amazonPayRegion"),
//   	AuthorizationTokenJsonKey: jsii.String("authorizationTokenJsonKey"),
//   	AuthorizationTokenSource: jsii.String("authorizationTokenSource"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput.html
//
type CfnPaymentCredentialProvider_AmazonPayConfigurationOutputProperty struct {
	// Contains information about a secret in AWS Secrets Manager.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput-authorizationtokenarn
	//
	AuthorizationTokenArn interface{} `field:"required" json:"authorizationTokenArn" yaml:"authorizationTokenArn"`
	// The Amazon Pay API environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput-environment
	//
	Environment *string `field:"required" json:"environment" yaml:"environment"`
	// The Amazon Pay merchant (seller) ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput-merchantid
	//
	MerchantId *string `field:"required" json:"merchantId" yaml:"merchantId"`
	// The Amazon Pay store (client) ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput-storeid
	//
	StoreId *string `field:"required" json:"storeId" yaml:"storeId"`
	// The Amazon Pay region the merchant's authorization token belongs to.
	//
	// AgentCore uses it to pick the Amazon Pay API host.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput-amazonpayregion
	//
	AmazonPayRegion *string `field:"optional" json:"amazonPayRegion" yaml:"amazonPayRegion"`
	// The JSON key within the secret that contains the authorization token value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput-authorizationtokenjsonkey
	//
	AuthorizationTokenJsonKey *string `field:"optional" json:"authorizationTokenJsonKey" yaml:"authorizationTokenJsonKey"`
	// The source of the secret.
	//
	// Use MANAGED for service-managed secrets or EXTERNAL for customer-provided secrets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationoutput-authorizationtokensource
	//
	AuthorizationTokenSource *string `field:"optional" json:"authorizationTokenSource" yaml:"authorizationTokenSource"`
}

