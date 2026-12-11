package awsbedrockagentcore


// Amazon Pay configuration with merchant identifiers and a delegated authorization token.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   amazonPayConfigurationInputProperty := &AmazonPayConfigurationInputProperty{
//   	AmazonPayRegion: jsii.String("amazonPayRegion"),
//   	Environment: jsii.String("environment"),
//   	MerchantId: jsii.String("merchantId"),
//   	StoreId: jsii.String("storeId"),
//
//   	// the properties below are optional
//   	AuthorizationToken: jsii.String("authorizationToken"),
//   	AuthorizationTokenConfig: &SecretReferenceProperty{
//   		JsonKey: jsii.String("jsonKey"),
//   		SecretId: jsii.String("secretId"),
//   	},
//   	AuthorizationTokenSource: jsii.String("authorizationTokenSource"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html
//
type CfnPaymentCredentialProvider_AmazonPayConfigurationInputProperty struct {
	// The Amazon Pay region the merchant's authorization token belongs to.
	//
	// AgentCore uses it to pick the Amazon Pay API host.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput-amazonpayregion
	//
	AmazonPayRegion *string `field:"required" json:"amazonPayRegion" yaml:"amazonPayRegion"`
	// The Amazon Pay API environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput-environment
	//
	Environment *string `field:"required" json:"environment" yaml:"environment"`
	// The Amazon Pay merchant (seller) ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput-merchantid
	//
	MerchantId *string `field:"required" json:"merchantId" yaml:"merchantId"`
	// The Amazon Pay store (client) ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput-storeid
	//
	StoreId *string `field:"required" json:"storeId" yaml:"storeId"`
	// The delegated authorization token, supplied inline.
	//
	// Mutually exclusive with AuthorizationTokenConfig.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput-authorizationtoken
	//
	AuthorizationToken *string `field:"optional" json:"authorizationToken" yaml:"authorizationToken"`
	// A reference to a customer-provided secret stored in AWS Secrets Manager.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput-authorizationtokenconfig
	//
	AuthorizationTokenConfig interface{} `field:"optional" json:"authorizationTokenConfig" yaml:"authorizationTokenConfig"`
	// The source of the secret.
	//
	// Use MANAGED for service-managed secrets or EXTERNAL for customer-provided secrets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput-authorizationtokensource
	//
	AuthorizationTokenSource *string `field:"optional" json:"authorizationTokenSource" yaml:"authorizationTokenSource"`
}

