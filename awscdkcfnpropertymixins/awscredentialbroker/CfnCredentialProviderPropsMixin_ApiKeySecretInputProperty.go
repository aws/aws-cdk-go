package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   apiKeySecretInputProperty := &ApiKeySecretInputProperty{
//   	ApiKey: jsii.String("apiKey"),
//   	ApiKeySecretReference: &SecretReferenceProperty{
//   		JsonKey: jsii.String("jsonKey"),
//   		SecretId: jsii.String("secretId"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeysecretinput.html
//
type CfnCredentialProviderPropsMixin_ApiKeySecretInputProperty struct {
	// An API key a credential provider presents to a third party.
	//
	// Write-only on the control plane:
	// supply it when creating or updating a provider and the service stores it in AWS Secrets
	// Manager, where reads return only the ARN of the secret holding it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeysecretinput.html#cfn-credentialbroker-credentialprovider-apikeysecretinput-apikey
	//
	ApiKey *string `field:"optional" json:"apiKey" yaml:"apiKey"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeysecretinput.html#cfn-credentialbroker-credentialprovider-apikeysecretinput-apikeysecretreference
	//
	ApiKeySecretReference interface{} `field:"optional" json:"apiKeySecretReference" yaml:"apiKeySecretReference"`
}

