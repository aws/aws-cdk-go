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
//   salesforceOAuthConfigurationOutputProperty := &SalesforceOAuthConfigurationOutputProperty{
//   	ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   		ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   		ClientId: jsii.String("clientId"),
//   		ClientSecretArn: jsii.String("clientSecretArn"),
//   		ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   		ClientSecretSource: jsii.String("clientSecretSource"),
//   	},
//   	OauthDiscovery: &OAuthDiscoveryProperty{
//   		AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   			Issuer: jsii.String("issuer"),
//   			TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   			// the properties below are optional
//   			AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   		},
//   		DiscoveryUrl: jsii.String("discoveryUrl"),
//   	},
//   	OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   		SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   			CredentialProvider: jsii.String("credentialProvider"),
//   			CredentialProviderSelf: credentialProviderSelf,
//   			IamIdentityCenter: iamIdentityCenter,
//   		},
//
//   		// the properties below are optional
//   		TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   			ActorTokenContent: jsii.String("actorTokenContent"),
//
//   			// the properties below are optional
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-salesforceoauthconfigurationoutput.html
//
type CfnCredentialProvider_SalesforceOAuthConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-salesforceoauthconfigurationoutput.html#cfn-credentialbroker-credentialprovider-salesforceoauthconfigurationoutput-clientauthenticationconfiguration
	//
	ClientAuthenticationConfiguration interface{} `field:"optional" json:"clientAuthenticationConfiguration" yaml:"clientAuthenticationConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-salesforceoauthconfigurationoutput.html#cfn-credentialbroker-credentialprovider-salesforceoauthconfigurationoutput-oauthdiscovery
	//
	OauthDiscovery interface{} `field:"optional" json:"oauthDiscovery" yaml:"oauthDiscovery"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-salesforceoauthconfigurationoutput.html#cfn-credentialbroker-credentialprovider-salesforceoauthconfigurationoutput-onbehalfoftokenexchangeconfiguration
	//
	OnBehalfOfTokenExchangeConfiguration interface{} `field:"optional" json:"onBehalfOfTokenExchangeConfiguration" yaml:"onBehalfOfTokenExchangeConfiguration"`
}

