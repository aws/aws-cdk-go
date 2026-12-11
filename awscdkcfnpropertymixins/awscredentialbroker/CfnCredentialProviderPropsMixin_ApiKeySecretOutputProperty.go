package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   apiKeySecretOutputProperty := &ApiKeySecretOutputProperty{
//   	ApiKeySecretArn: jsii.String("apiKeySecretArn"),
//   	ApiKeySecretJsonKey: jsii.String("apiKeySecretJsonKey"),
//   	ApiKeySecretSource: jsii.String("apiKeySecretSource"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeysecretoutput.html
//
type CfnCredentialProviderPropsMixin_ApiKeySecretOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeysecretoutput.html#cfn-credentialbroker-credentialprovider-apikeysecretoutput-apikeysecretarn
	//
	ApiKeySecretArn *string `field:"optional" json:"apiKeySecretArn" yaml:"apiKeySecretArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeysecretoutput.html#cfn-credentialbroker-credentialprovider-apikeysecretoutput-apikeysecretjsonkey
	//
	ApiKeySecretJsonKey *string `field:"optional" json:"apiKeySecretJsonKey" yaml:"apiKeySecretJsonKey"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeysecretoutput.html#cfn-credentialbroker-credentialprovider-apikeysecretoutput-apikeysecretsource
	//
	ApiKeySecretSource *string `field:"optional" json:"apiKeySecretSource" yaml:"apiKeySecretSource"`
}

