package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   apiKeyCredentialProviderConfigurationInputProperty := &ApiKeyCredentialProviderConfigurationInputProperty{
//   	ApiKeySecretInput: &ApiKeySecretInputProperty{
//   		ApiKey: jsii.String("apiKey"),
//   		ApiKeySecretReference: &SecretReferenceProperty{
//   			JsonKey: jsii.String("jsonKey"),
//   			SecretId: jsii.String("secretId"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeycredentialproviderconfigurationinput.html
//
type CfnCredentialProviderPropsMixin_ApiKeyCredentialProviderConfigurationInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeycredentialproviderconfigurationinput.html#cfn-credentialbroker-credentialprovider-apikeycredentialproviderconfigurationinput-apikeysecretinput
	//
	ApiKeySecretInput interface{} `field:"optional" json:"apiKeySecretInput" yaml:"apiKeySecretInput"`
}

