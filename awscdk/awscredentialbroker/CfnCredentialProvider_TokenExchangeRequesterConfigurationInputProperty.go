package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var noClient interface{}
//
//   tokenExchangeRequesterConfigurationInputProperty := &TokenExchangeRequesterConfigurationInputProperty{
//   	NoClient: noClient,
//   	RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   		ClientId: jsii.String("clientId"),
//
//   		// the properties below are optional
//   		ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   		ClientSecret: &ClientSecretInputProperty{
//   			ClientSecret: jsii.String("clientSecret"),
//   			ClientSecretReference: &SecretReferenceProperty{
//   				JsonKey: jsii.String("jsonKey"),
//   				SecretId: jsii.String("secretId"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangerequesterconfigurationinput.html
//
type CfnCredentialProvider_TokenExchangeRequesterConfigurationInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangerequesterconfigurationinput.html#cfn-credentialbroker-credentialprovider-tokenexchangerequesterconfigurationinput-noclient
	//
	NoClient interface{} `field:"optional" json:"noClient" yaml:"noClient"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangerequesterconfigurationinput.html#cfn-credentialbroker-credentialprovider-tokenexchangerequesterconfigurationinput-requesterclientauthenticationconfiguration
	//
	RequesterClientAuthenticationConfiguration interface{} `field:"optional" json:"requesterClientAuthenticationConfiguration" yaml:"requesterClientAuthenticationConfiguration"`
}

