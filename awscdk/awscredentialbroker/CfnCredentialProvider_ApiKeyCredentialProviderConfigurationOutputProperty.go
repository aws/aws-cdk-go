package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   apiKeyCredentialProviderConfigurationOutputProperty := &ApiKeyCredentialProviderConfigurationOutputProperty{
//   	ApiKeySecretOutput: &ApiKeySecretOutputProperty{
//   		ApiKeySecretArn: jsii.String("apiKeySecretArn"),
//   		ApiKeySecretSource: jsii.String("apiKeySecretSource"),
//
//   		// the properties below are optional
//   		ApiKeySecretJsonKey: jsii.String("apiKeySecretJsonKey"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeycredentialproviderconfigurationoutput.html
//
type CfnCredentialProvider_ApiKeyCredentialProviderConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeycredentialproviderconfigurationoutput.html#cfn-credentialbroker-credentialprovider-apikeycredentialproviderconfigurationoutput-apikeysecretoutput
	//
	ApiKeySecretOutput interface{} `field:"optional" json:"apiKeySecretOutput" yaml:"apiKeySecretOutput"`
}

