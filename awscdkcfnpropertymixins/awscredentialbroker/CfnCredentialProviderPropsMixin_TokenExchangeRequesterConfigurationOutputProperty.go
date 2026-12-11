package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var noClient interface{}
//
//   tokenExchangeRequesterConfigurationOutputProperty := &TokenExchangeRequesterConfigurationOutputProperty{
//   	NoClient: noClient,
//   	RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   		ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   		ClientId: jsii.String("clientId"),
//   		ClientSecretArn: jsii.String("clientSecretArn"),
//   		ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   		ClientSecretSource: jsii.String("clientSecretSource"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangerequesterconfigurationoutput.html
//
type CfnCredentialProviderPropsMixin_TokenExchangeRequesterConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangerequesterconfigurationoutput.html#cfn-credentialbroker-credentialprovider-tokenexchangerequesterconfigurationoutput-noclient
	//
	NoClient interface{} `field:"optional" json:"noClient" yaml:"noClient"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangerequesterconfigurationoutput.html#cfn-credentialbroker-credentialprovider-tokenexchangerequesterconfigurationoutput-requesterclientauthenticationconfiguration
	//
	RequesterClientAuthenticationConfiguration interface{} `field:"optional" json:"requesterClientAuthenticationConfiguration" yaml:"requesterClientAuthenticationConfiguration"`
}

