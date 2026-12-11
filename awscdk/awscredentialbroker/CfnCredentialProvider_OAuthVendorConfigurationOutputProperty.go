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
//   oAuthVendorConfigurationOutputProperty := &OAuthVendorConfigurationOutputProperty{
//   	AtlassianConfiguration: &AtlassianOAuthConfigurationOutputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecretArn: jsii.String("clientSecretArn"),
//   			ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   		OauthDiscovery: &OAuthDiscoveryProperty{
//   			AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   				Issuer: jsii.String("issuer"),
//   				TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   				// the properties below are optional
//   				AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   		},
//   	},
//   	CognitoConfiguration: &CognitoOAuthConfigurationOutputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecretArn: jsii.String("clientSecretArn"),
//   			ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   		OauthDiscovery: &OAuthDiscoveryProperty{
//   			AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   				Issuer: jsii.String("issuer"),
//   				TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   				// the properties below are optional
//   				AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   		},
//   		OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   			SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   				CredentialProvider: jsii.String("credentialProvider"),
//   				CredentialProviderSelf: credentialProviderSelf,
//   				IamIdentityCenter: iamIdentityCenter,
//   			},
//
//   			// the properties below are optional
//   			TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   				ActorTokenContent: jsii.String("actorTokenContent"),
//
//   				// the properties below are optional
//   				ActorTokenScopes: &[]*string{
//   					jsii.String("actorTokenScopes"),
//   				},
//   			},
//   			TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   				NoClient: noClient,
//   				RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   			},
//   		},
//   	},
//   	CustomConfiguration: &CustomOAuthConfigurationOutputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecretArn: jsii.String("clientSecretArn"),
//   			ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   		OauthDiscovery: &OAuthDiscoveryProperty{
//   			AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   				Issuer: jsii.String("issuer"),
//   				TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   				// the properties below are optional
//   				AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   		},
//   		OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   			SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   				CredentialProvider: jsii.String("credentialProvider"),
//   				CredentialProviderSelf: credentialProviderSelf,
//   				IamIdentityCenter: iamIdentityCenter,
//   			},
//
//   			// the properties below are optional
//   			TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   				ActorTokenContent: jsii.String("actorTokenContent"),
//
//   				// the properties below are optional
//   				ActorTokenScopes: &[]*string{
//   					jsii.String("actorTokenScopes"),
//   				},
//   			},
//   			TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   				NoClient: noClient,
//   				RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   			},
//   		},
//   	},
//   	GithubConfiguration: &GithubOAuthConfigurationOutputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecretArn: jsii.String("clientSecretArn"),
//   			ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   		OauthDiscovery: &OAuthDiscoveryProperty{
//   			AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   				Issuer: jsii.String("issuer"),
//   				TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   				// the properties below are optional
//   				AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   		},
//   	},
//   	GoogleConfiguration: &GoogleOAuthConfigurationOutputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecretArn: jsii.String("clientSecretArn"),
//   			ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   		OauthDiscovery: &OAuthDiscoveryProperty{
//   			AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   				Issuer: jsii.String("issuer"),
//   				TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   				// the properties below are optional
//   				AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   		},
//   	},
//   	LinkedinConfiguration: &LinkedinOAuthConfigurationOutputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecretArn: jsii.String("clientSecretArn"),
//   			ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   		OauthDiscovery: &OAuthDiscoveryProperty{
//   			AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   				Issuer: jsii.String("issuer"),
//   				TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   				// the properties below are optional
//   				AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   		},
//   	},
//   	MicrosoftConfiguration: &MicrosoftOAuthConfigurationOutputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecretArn: jsii.String("clientSecretArn"),
//   			ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   		OauthDiscovery: &OAuthDiscoveryProperty{
//   			AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   				Issuer: jsii.String("issuer"),
//   				TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   				// the properties below are optional
//   				AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   		},
//   		OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   			SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   				CredentialProvider: jsii.String("credentialProvider"),
//   				CredentialProviderSelf: credentialProviderSelf,
//   				IamIdentityCenter: iamIdentityCenter,
//   			},
//
//   			// the properties below are optional
//   			TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   				ActorTokenContent: jsii.String("actorTokenContent"),
//
//   				// the properties below are optional
//   				ActorTokenScopes: &[]*string{
//   					jsii.String("actorTokenScopes"),
//   				},
//   			},
//   			TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   				NoClient: noClient,
//   				RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   			},
//   		},
//   	},
//   	OktaConfiguration: &OktaOAuthConfigurationOutputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecretArn: jsii.String("clientSecretArn"),
//   			ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   		OauthDiscovery: &OAuthDiscoveryProperty{
//   			AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   				Issuer: jsii.String("issuer"),
//   				TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   				// the properties below are optional
//   				AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   		},
//   		OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   			SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   				CredentialProvider: jsii.String("credentialProvider"),
//   				CredentialProviderSelf: credentialProviderSelf,
//   				IamIdentityCenter: iamIdentityCenter,
//   			},
//
//   			// the properties below are optional
//   			TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   				ActorTokenContent: jsii.String("actorTokenContent"),
//
//   				// the properties below are optional
//   				ActorTokenScopes: &[]*string{
//   					jsii.String("actorTokenScopes"),
//   				},
//   			},
//   			TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   				NoClient: noClient,
//   				RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   			},
//   		},
//   	},
//   	SalesforceConfiguration: &SalesforceOAuthConfigurationOutputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecretArn: jsii.String("clientSecretArn"),
//   			ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   		OauthDiscovery: &OAuthDiscoveryProperty{
//   			AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   				Issuer: jsii.String("issuer"),
//   				TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   				// the properties below are optional
//   				AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   		},
//   		OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   			SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   				CredentialProvider: jsii.String("credentialProvider"),
//   				CredentialProviderSelf: credentialProviderSelf,
//   				IamIdentityCenter: iamIdentityCenter,
//   			},
//
//   			// the properties below are optional
//   			TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   				ActorTokenContent: jsii.String("actorTokenContent"),
//
//   				// the properties below are optional
//   				ActorTokenScopes: &[]*string{
//   					jsii.String("actorTokenScopes"),
//   				},
//   			},
//   			TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   				NoClient: noClient,
//   				RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   			},
//   		},
//   	},
//   	SlackConfiguration: &SlackOAuthConfigurationOutputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   			ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   			ClientId: jsii.String("clientId"),
//   			ClientSecretArn: jsii.String("clientSecretArn"),
//   			ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   			ClientSecretSource: jsii.String("clientSecretSource"),
//   		},
//   		OauthDiscovery: &OAuthDiscoveryProperty{
//   			AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   				Issuer: jsii.String("issuer"),
//   				TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   				// the properties below are optional
//   				AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationoutput.html
//
type CfnCredentialProvider_OAuthVendorConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationoutput-atlassianconfiguration
	//
	AtlassianConfiguration interface{} `field:"optional" json:"atlassianConfiguration" yaml:"atlassianConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationoutput-cognitoconfiguration
	//
	CognitoConfiguration interface{} `field:"optional" json:"cognitoConfiguration" yaml:"cognitoConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationoutput-customconfiguration
	//
	CustomConfiguration interface{} `field:"optional" json:"customConfiguration" yaml:"customConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationoutput-githubconfiguration
	//
	GithubConfiguration interface{} `field:"optional" json:"githubConfiguration" yaml:"githubConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationoutput-googleconfiguration
	//
	GoogleConfiguration interface{} `field:"optional" json:"googleConfiguration" yaml:"googleConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationoutput-linkedinconfiguration
	//
	LinkedinConfiguration interface{} `field:"optional" json:"linkedinConfiguration" yaml:"linkedinConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationoutput-microsoftconfiguration
	//
	MicrosoftConfiguration interface{} `field:"optional" json:"microsoftConfiguration" yaml:"microsoftConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationoutput-oktaconfiguration
	//
	OktaConfiguration interface{} `field:"optional" json:"oktaConfiguration" yaml:"oktaConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationoutput-salesforceconfiguration
	//
	SalesforceConfiguration interface{} `field:"optional" json:"salesforceConfiguration" yaml:"salesforceConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationoutput-slackconfiguration
	//
	SlackConfiguration interface{} `field:"optional" json:"slackConfiguration" yaml:"slackConfiguration"`
}

