package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   clientAuthenticationConfigurationInputProperty := &ClientAuthenticationConfigurationInputProperty{
//   	ClientId: jsii.String("clientId"),
//
//   	// the properties below are optional
//   	ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   	ClientSecret: &ClientSecretInputProperty{
//   		ClientSecret: jsii.String("clientSecret"),
//   		ClientSecretReference: &SecretReferenceProperty{
//   			JsonKey: jsii.String("jsonKey"),
//   			SecretId: jsii.String("secretId"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientauthenticationconfigurationinput.html
//
type CfnCredentialProvider_ClientAuthenticationConfigurationInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientauthenticationconfigurationinput.html#cfn-credentialbroker-credentialprovider-clientauthenticationconfigurationinput-clientid
	//
	ClientId *string `field:"required" json:"clientId" yaml:"clientId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientauthenticationconfigurationinput.html#cfn-credentialbroker-credentialprovider-clientauthenticationconfigurationinput-clientauthenticationmethod
	//
	ClientAuthenticationMethod *string `field:"optional" json:"clientAuthenticationMethod" yaml:"clientAuthenticationMethod"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientauthenticationconfigurationinput.html#cfn-credentialbroker-credentialprovider-clientauthenticationconfigurationinput-clientsecret
	//
	ClientSecret interface{} `field:"optional" json:"clientSecret" yaml:"clientSecret"`
}

