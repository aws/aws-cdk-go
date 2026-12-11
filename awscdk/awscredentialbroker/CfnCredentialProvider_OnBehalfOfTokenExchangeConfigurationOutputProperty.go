package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var credentialProviderSelf interface{}
//   var iamIdentityCenter interface{}
//   var noClient interface{}
//
//   onBehalfOfTokenExchangeConfigurationOutputProperty := &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   	SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   		CredentialProvider: jsii.String("credentialProvider"),
//   		CredentialProviderSelf: credentialProviderSelf,
//   		IamIdentityCenter: iamIdentityCenter,
//   	},
//
//   	// the properties below are optional
//   	TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   		ActorTokenContent: jsii.String("actorTokenContent"),
//
//   		// the properties below are optional
//   		ActorTokenScopes: &[]*string{
//   			jsii.String("actorTokenScopes"),
//   		},
//   	},
//   	TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   		NoClient: noClient,
//   		RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecretArn: jsii.String("clientSecretArn"),
//   			ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput.html
//
type CfnCredentialProvider_OnBehalfOfTokenExchangeConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput.html#cfn-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput-subjecttokensource
	//
	SubjectTokenSource interface{} `field:"required" json:"subjectTokenSource" yaml:"subjectTokenSource"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput.html#cfn-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput-tokenexchangeactorconfiguration
	//
	TokenExchangeActorConfiguration interface{} `field:"optional" json:"tokenExchangeActorConfiguration" yaml:"tokenExchangeActorConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput.html#cfn-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput-tokenexchangerequesterconfiguration
	//
	TokenExchangeRequesterConfiguration interface{} `field:"optional" json:"tokenExchangeRequesterConfiguration" yaml:"tokenExchangeRequesterConfiguration"`
}

