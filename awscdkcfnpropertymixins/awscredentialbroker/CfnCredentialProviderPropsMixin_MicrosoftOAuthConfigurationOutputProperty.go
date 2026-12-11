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
//   microsoftOAuthConfigurationOutputProperty := &MicrosoftOAuthConfigurationOutputProperty{
//   	ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   		ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   		ClientId: jsii.String("clientId"),
//   		ClientSecretArn: jsii.String("clientSecretArn"),
//   		ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   		ClientSecretSource: jsii.String("clientSecretSource"),
//   	},
//   	OauthDiscovery: &OAuthDiscoveryProperty{
//   		AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   			AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   			Issuer: jsii.String("issuer"),
//   			TokenEndpoint: jsii.String("tokenEndpoint"),
//   		},
//   		DiscoveryUrl: jsii.String("discoveryUrl"),
//   	},
//   	OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   		SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   			CredentialProvider: jsii.String("credentialProvider"),
//   			CredentialProviderSelf: credentialProviderSelf,
//   			IamIdentityCenter: iamIdentityCenter,
//   		},
//   		TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   			ActorTokenContent: jsii.String("actorTokenContent"),
//   			ActorTokenScopes: &[]*string{
//   				jsii.String("actorTokenScopes"),
//   			},
//   		},
//   		TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   			NoClient: noClient,
//   			RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
//   				ClientSecretArn: jsii.String("clientSecretArn"),
//   				ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   				ClientSecretSource: jsii.String("clientSecretSource"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-microsoftoauthconfigurationoutput.html
//
type CfnCredentialProviderPropsMixin_MicrosoftOAuthConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-microsoftoauthconfigurationoutput.html#cfn-credentialbroker-credentialprovider-microsoftoauthconfigurationoutput-clientauthenticationconfiguration
	//
	ClientAuthenticationConfiguration interface{} `field:"optional" json:"clientAuthenticationConfiguration" yaml:"clientAuthenticationConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-microsoftoauthconfigurationoutput.html#cfn-credentialbroker-credentialprovider-microsoftoauthconfigurationoutput-oauthdiscovery
	//
	OauthDiscovery interface{} `field:"optional" json:"oauthDiscovery" yaml:"oauthDiscovery"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-microsoftoauthconfigurationoutput.html#cfn-credentialbroker-credentialprovider-microsoftoauthconfigurationoutput-onbehalfoftokenexchangeconfiguration
	//
	OnBehalfOfTokenExchangeConfiguration interface{} `field:"optional" json:"onBehalfOfTokenExchangeConfiguration" yaml:"onBehalfOfTokenExchangeConfiguration"`
}

