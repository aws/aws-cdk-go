package awsbedrockagentcore


// The configuration for a single policy information provider on the policy engine.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var iam interface{}
//
//   policyInformationProviderConfigurationProperty := &PolicyInformationProviderConfigurationProperty{
//   	CredentialProvider: &PolicyInformationProviderCredentialProviderProperty{
//   		ApiKey: &ApiKeyCredentialProviderProperty{
//   			Arn: jsii.String("arn"),
//   		},
//   		Iam: iam,
//   	},
//
//   	// the properties below are optional
//   	Url: jsii.String("url"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-policyengine-policyinformationproviderconfiguration.html
//
type CfnPolicyEngine_PolicyInformationProviderConfigurationProperty struct {
	// The credential provider a policy information provider uses to authenticate outbound requests.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-policyengine-policyinformationproviderconfiguration.html#cfn-bedrockagentcore-policyengine-policyinformationproviderconfiguration-credentialprovider
	//
	CredentialProvider interface{} `field:"required" json:"credentialProvider" yaml:"credentialProvider"`
	// The HTTPS endpoint the policy information provider calls.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-policyengine-policyinformationproviderconfiguration.html#cfn-bedrockagentcore-policyengine-policyinformationproviderconfiguration-url
	//
	Url *string `field:"optional" json:"url" yaml:"url"`
}

