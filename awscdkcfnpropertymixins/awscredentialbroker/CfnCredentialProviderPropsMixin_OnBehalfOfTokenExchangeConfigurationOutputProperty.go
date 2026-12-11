package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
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
//   	TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   		ActorTokenContent: jsii.String("actorTokenContent"),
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
type CfnCredentialProviderPropsMixin_OnBehalfOfTokenExchangeConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput.html#cfn-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput-subjecttokensource
	//
	SubjectTokenSource interface{} `field:"optional" json:"subjectTokenSource" yaml:"subjectTokenSource"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput.html#cfn-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput-tokenexchangeactorconfiguration
	//
	TokenExchangeActorConfiguration interface{} `field:"optional" json:"tokenExchangeActorConfiguration" yaml:"tokenExchangeActorConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput.html#cfn-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationoutput-tokenexchangerequesterconfiguration
	//
	TokenExchangeRequesterConfiguration interface{} `field:"optional" json:"tokenExchangeRequesterConfiguration" yaml:"tokenExchangeRequesterConfiguration"`
}

