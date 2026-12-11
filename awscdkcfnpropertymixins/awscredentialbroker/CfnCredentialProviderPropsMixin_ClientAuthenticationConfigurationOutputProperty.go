package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   clientAuthenticationConfigurationOutputProperty := &ClientAuthenticationConfigurationOutputProperty{
//   	ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   	ClientId: jsii.String("clientId"),
//   	ClientSecretArn: jsii.String("clientSecretArn"),
//   	ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   	ClientSecretSource: jsii.String("clientSecretSource"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientauthenticationconfigurationoutput.html
//
type CfnCredentialProviderPropsMixin_ClientAuthenticationConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientauthenticationconfigurationoutput.html#cfn-credentialbroker-credentialprovider-clientauthenticationconfigurationoutput-clientauthenticationmethod
	//
	ClientAuthenticationMethod *string `field:"optional" json:"clientAuthenticationMethod" yaml:"clientAuthenticationMethod"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientauthenticationconfigurationoutput.html#cfn-credentialbroker-credentialprovider-clientauthenticationconfigurationoutput-clientid
	//
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientauthenticationconfigurationoutput.html#cfn-credentialbroker-credentialprovider-clientauthenticationconfigurationoutput-clientsecretarn
	//
	ClientSecretArn *string `field:"optional" json:"clientSecretArn" yaml:"clientSecretArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientauthenticationconfigurationoutput.html#cfn-credentialbroker-credentialprovider-clientauthenticationconfigurationoutput-clientsecretjsonkey
	//
	ClientSecretJsonKey *string `field:"optional" json:"clientSecretJsonKey" yaml:"clientSecretJsonKey"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientauthenticationconfigurationoutput.html#cfn-credentialbroker-credentialprovider-clientauthenticationconfigurationoutput-clientsecretsource
	//
	ClientSecretSource *string `field:"optional" json:"clientSecretSource" yaml:"clientSecretSource"`
}

