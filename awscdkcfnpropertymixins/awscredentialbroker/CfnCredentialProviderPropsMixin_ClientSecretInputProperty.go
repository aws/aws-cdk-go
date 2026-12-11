package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   clientSecretInputProperty := &ClientSecretInputProperty{
//   	ClientSecret: jsii.String("clientSecret"),
//   	ClientSecretReference: &SecretReferenceProperty{
//   		JsonKey: jsii.String("jsonKey"),
//   		SecretId: jsii.String("secretId"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientsecretinput.html
//
type CfnCredentialProviderPropsMixin_ClientSecretInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientsecretinput.html#cfn-credentialbroker-credentialprovider-clientsecretinput-clientsecret
	//
	ClientSecret *string `field:"optional" json:"clientSecret" yaml:"clientSecret"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-clientsecretinput.html#cfn-credentialbroker-credentialprovider-clientsecretinput-clientsecretreference
	//
	ClientSecretReference interface{} `field:"optional" json:"clientSecretReference" yaml:"clientSecretReference"`
}

