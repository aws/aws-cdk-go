package awsbedrockagentcore


// Amazon Pay configuration with merchant identifiers and a delegated authorization token.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   amazonPayConfigurationInputProperty := &AmazonPayConfigurationInputProperty{
//   	AmazonPayRegion: jsii.String("amazonPayRegion"),
//   	AuthorizationToken: jsii.String("authorizationToken"),
//   	AuthorizationTokenConfig: &SecretReferenceProperty{
//   		JsonKey: jsii.String("jsonKey"),
//   		SecretId: jsii.String("secretId"),
//   	},
//   	AuthorizationTokenSource: jsii.String("authorizationTokenSource"),
//   	Environment: jsii.String("environment"),
//   	MerchantId: jsii.String("merchantId"),
//   	StoreId: jsii.String("storeId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html
//
type CfnPaymentCredentialProviderPropsMixin_AmazonPayConfigurationInputProperty struct {
	// The Amazon Pay region the merchant's authorization token belongs to.
	//
	// AgentCore uses it to pick the Amazon Pay API host.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput-amazonpayregion
	//
	AmazonPayRegion *string `field:"optional" json:"amazonPayRegion" yaml:"amazonPayRegion"`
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
	// The Amazon Pay API environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput-environment
	//
	Environment *string `field:"optional" json:"environment" yaml:"environment"`
	// The Amazon Pay merchant (seller) ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput-merchantid
	//
	MerchantId *string `field:"optional" json:"merchantId" yaml:"merchantId"`
	// The Amazon Pay store (client) ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput.html#cfn-bedrockagentcore-paymentcredentialprovider-amazonpayconfigurationinput-storeid
	//
	StoreId *string `field:"optional" json:"storeId" yaml:"storeId"`
}

