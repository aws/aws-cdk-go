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
//   onBehalfOfTokenExchangeConfigurationInputProperty := &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   	SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   		CredentialProvider: jsii.String("credentialProvider"),
//   		CredentialProviderSelf: credentialProviderSelf,
//   		IamIdentityCenter: iamIdentityCenter,
//   	},
//   	TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   		ActorTokenContent: jsii.String("actorTokenContent"),
//   		ActorTokenScopes: &[]*string{
//   			jsii.String("actorTokenScopes"),
//   		},
//   	},
//   	TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   		NoClient: noClient,
//   		RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecret: &ClientSecretInputProperty{
//   				ClientSecret: jsii.String("clientSecret"),
//   				ClientSecretReference: &SecretReferenceProperty{
//   					JsonKey: jsii.String("jsonKey"),
//   					SecretId: jsii.String("secretId"),
//   				},
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationinput.html
//
type CfnCredentialProviderPropsMixin_OnBehalfOfTokenExchangeConfigurationInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationinput.html#cfn-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationinput-subjecttokensource
	//
	SubjectTokenSource interface{} `field:"optional" json:"subjectTokenSource" yaml:"subjectTokenSource"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationinput.html#cfn-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationinput-tokenexchangeactorconfiguration
	//
	TokenExchangeActorConfiguration interface{} `field:"optional" json:"tokenExchangeActorConfiguration" yaml:"tokenExchangeActorConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationinput.html#cfn-credentialbroker-credentialprovider-onbehalfoftokenexchangeconfigurationinput-tokenexchangerequesterconfiguration
	//
	TokenExchangeRequesterConfiguration interface{} `field:"optional" json:"tokenExchangeRequesterConfiguration" yaml:"tokenExchangeRequesterConfiguration"`
}

