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
//   cognitoOAuthConfigurationInputProperty := &CognitoOAuthConfigurationInputProperty{
//   	UserPoolId: jsii.String("userPoolId"),
//
//   	// the properties below are optional
//   	ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   	CognitoRegion: jsii.String("cognitoRegion"),
//   	OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   		SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   			CredentialProvider: jsii.String("credentialProvider"),
//   			CredentialProviderSelf: credentialProviderSelf,
//   			IamIdentityCenter: iamIdentityCenter,
//   		},
//
//   		// the properties below are optional
//   		TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   			ActorTokenContent: jsii.String("actorTokenContent"),
//
//   			// the properties below are optional
//   			ActorTokenScopes: &[]*string{
//   				jsii.String("actorTokenScopes"),
//   			},
//   		},
//   		TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   			NoClient: noClient,
//   			RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   				ClientId: jsii.String("clientId"),
//
//   				// the properties below are optional
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientSecret: &ClientSecretInputProperty{
//   					ClientSecret: jsii.String("clientSecret"),
//   					ClientSecretReference: &SecretReferenceProperty{
//   						JsonKey: jsii.String("jsonKey"),
//   						SecretId: jsii.String("secretId"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-cognitooauthconfigurationinput.html
//
type CfnCredentialProvider_CognitoOAuthConfigurationInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-cognitooauthconfigurationinput.html#cfn-credentialbroker-credentialprovider-cognitooauthconfigurationinput-userpoolid
	//
	UserPoolId *string `field:"required" json:"userPoolId" yaml:"userPoolId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-cognitooauthconfigurationinput.html#cfn-credentialbroker-credentialprovider-cognitooauthconfigurationinput-clientauthenticationconfiguration
	//
	ClientAuthenticationConfiguration interface{} `field:"optional" json:"clientAuthenticationConfiguration" yaml:"clientAuthenticationConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-cognitooauthconfigurationinput.html#cfn-credentialbroker-credentialprovider-cognitooauthconfigurationinput-cognitoregion
	//
	CognitoRegion *string `field:"optional" json:"cognitoRegion" yaml:"cognitoRegion"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-cognitooauthconfigurationinput.html#cfn-credentialbroker-credentialprovider-cognitooauthconfigurationinput-onbehalfoftokenexchangeconfiguration
	//
	OnBehalfOfTokenExchangeConfiguration interface{} `field:"optional" json:"onBehalfOfTokenExchangeConfiguration" yaml:"onBehalfOfTokenExchangeConfiguration"`
}

