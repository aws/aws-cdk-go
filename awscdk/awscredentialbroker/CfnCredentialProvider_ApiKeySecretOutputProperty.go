package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   apiKeySecretOutputProperty := &ApiKeySecretOutputProperty{
//   	ApiKeySecretArn: jsii.String("apiKeySecretArn"),
//   	ApiKeySecretSource: jsii.String("apiKeySecretSource"),
//
//   	// the properties below are optional
//   	ApiKeySecretJsonKey: jsii.String("apiKeySecretJsonKey"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeysecretoutput.html
//
type CfnCredentialProvider_ApiKeySecretOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeysecretoutput.html#cfn-credentialbroker-credentialprovider-apikeysecretoutput-apikeysecretarn
	//
	ApiKeySecretArn *string `field:"required" json:"apiKeySecretArn" yaml:"apiKeySecretArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeysecretoutput.html#cfn-credentialbroker-credentialprovider-apikeysecretoutput-apikeysecretsource
	//
	ApiKeySecretSource *string `field:"required" json:"apiKeySecretSource" yaml:"apiKeySecretSource"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-apikeysecretoutput.html#cfn-credentialbroker-credentialprovider-apikeysecretoutput-apikeysecretjsonkey
	//
	ApiKeySecretJsonKey *string `field:"optional" json:"apiKeySecretJsonKey" yaml:"apiKeySecretJsonKey"`
}

