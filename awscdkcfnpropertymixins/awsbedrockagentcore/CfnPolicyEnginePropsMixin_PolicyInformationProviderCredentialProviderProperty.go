package awsbedrockagentcore


// The credential provider a policy information provider uses to authenticate outbound requests.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var iam interface{}
//
//   policyInformationProviderCredentialProviderProperty := &PolicyInformationProviderCredentialProviderProperty{
//   	ApiKey: &ApiKeyCredentialProviderProperty{
//   		Arn: jsii.String("arn"),
//   	},
//   	Iam: iam,
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-policyengine-policyinformationprovidercredentialprovider.html
//
type CfnPolicyEnginePropsMixin_PolicyInformationProviderCredentialProviderProperty struct {
	// An API key credential provider used by a policy information provider to authenticate outbound requests.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-policyengine-policyinformationprovidercredentialprovider.html#cfn-bedrockagentcore-policyengine-policyinformationprovidercredentialprovider-apikey
	//
	ApiKey interface{} `field:"optional" json:"apiKey" yaml:"apiKey"`
	// Marker indicating the policy information provider authenticates using the policy engine's IAM identity.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-policyengine-policyinformationprovidercredentialprovider.html#cfn-bedrockagentcore-policyengine-policyinformationprovidercredentialprovider-iam
	//
	Iam interface{} `field:"optional" json:"iam" yaml:"iam"`
}

