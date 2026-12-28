package awsbedrockagentcore


// An API key credential provider used by a policy information provider to authenticate outbound requests.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   apiKeyCredentialProviderProperty := &ApiKeyCredentialProviderProperty{
//   	Arn: jsii.String("arn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-policyengine-apikeycredentialprovider.html
//
type CfnPolicyEnginePropsMixin_ApiKeyCredentialProviderProperty struct {
	// The ARN of the API key credential provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-policyengine-apikeycredentialprovider.html#cfn-bedrockagentcore-policyengine-apikeycredentialprovider-arn
	//
	Arn *string `field:"optional" json:"arn" yaml:"arn"`
}

