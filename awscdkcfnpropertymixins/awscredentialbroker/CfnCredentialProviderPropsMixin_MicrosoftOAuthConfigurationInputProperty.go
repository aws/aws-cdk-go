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
//   microsoftOAuthConfigurationInputProperty := &MicrosoftOAuthConfigurationInputProperty{
//   	ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   		ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   		ClientId: jsii.String("clientId"),
//   		ClientSecret: &ClientSecretInputProperty{
//   			ClientSecret: jsii.String("clientSecret"),
//   			ClientSecretReference: &SecretReferenceProperty{
//   				JsonKey: jsii.String("jsonKey"),
//   				SecretId: jsii.String("secretId"),
//   			},
//   		},
//   	},
//   	OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   		SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   			CredentialProvider: jsii.String("credentialProvider"),
//   			CredentialProviderSelf: credentialProviderSelf,
//   			IamIdentityCenter: iamIdentityCenter,
//   		},
//   		TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   			ActorTokenContent: jsii.String("actorTokenContent"),
//   			ActorTokenScopes: &[]*string{
//   				jsii.String("actorTokenScopes"),
//   			},
//   		},
//   		TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   			NoClient: noClient,
//   			RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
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
//   	TenantId: jsii.String("tenantId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-microsoftoauthconfigurationinput.html
//
type CfnCredentialProviderPropsMixin_MicrosoftOAuthConfigurationInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-microsoftoauthconfigurationinput.html#cfn-credentialbroker-credentialprovider-microsoftoauthconfigurationinput-clientauthenticationconfiguration
	//
	ClientAuthenticationConfiguration interface{} `field:"optional" json:"clientAuthenticationConfiguration" yaml:"clientAuthenticationConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-microsoftoauthconfigurationinput.html#cfn-credentialbroker-credentialprovider-microsoftoauthconfigurationinput-onbehalfoftokenexchangeconfiguration
	//
	OnBehalfOfTokenExchangeConfiguration interface{} `field:"optional" json:"onBehalfOfTokenExchangeConfiguration" yaml:"onBehalfOfTokenExchangeConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-microsoftoauthconfigurationinput.html#cfn-credentialbroker-credentialprovider-microsoftoauthconfigurationinput-tenantid
	//
	TenantId *string `field:"optional" json:"tenantId" yaml:"tenantId"`
}

