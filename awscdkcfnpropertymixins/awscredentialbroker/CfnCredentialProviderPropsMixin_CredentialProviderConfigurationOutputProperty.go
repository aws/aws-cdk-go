package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var credentialProviderSelf interface{}
//   var iamIdentityCenter interface{}
//   var noClient interface{}
//   var serviceManaged interface{}
//
//   credentialProviderConfigurationOutputProperty := &CredentialProviderConfigurationOutputProperty{
//   	ApiKeyConfiguration: &ApiKeyCredentialProviderConfigurationOutputProperty{
//   		ApiKeySecretOutput: &ApiKeySecretOutputProperty{
//   			ApiKeySecretArn: jsii.String("apiKeySecretArn"),
//   			ApiKeySecretJsonKey: jsii.String("apiKeySecretJsonKey"),
//   			ApiKeySecretSource: jsii.String("apiKeySecretSource"),
//   		},
//   	},
//   	OauthConfiguration: &OAuthCredentialProviderConfigurationOutputProperty{
//   		AllowedGrantTypes: &[]*string{
//   			jsii.String("allowedGrantTypes"),
//   		},
//   		AllowedSessionBindingUrls: &[]*string{
//   			jsii.String("allowedSessionBindingUrls"),
//   		},
//   		CallbackUrls: &[]*string{
//   			jsii.String("callbackUrls"),
//   		},
//   		EncryptionConfiguration: &EncryptionConfigurationProperty{
//   			CustomerManaged: &CustomerManagedEncryptionProperty{
//   				KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   			},
//   			ServiceManaged: serviceManaged,
//   		},
//   		EncryptionSource: jsii.String("encryptionSource"),
//   		IdcInstanceArn: jsii.String("idcInstanceArn"),
//   		IdentityCenterApplicationArn: jsii.String("identityCenterApplicationArn"),
//   		VendorConfigurationOutput: &OAuthVendorConfigurationOutputProperty{
//   			AtlassianConfiguration: &AtlassianOAuthConfigurationOutputProperty{
//   				ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   				OauthDiscovery: &OAuthDiscoveryProperty{
//   					AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   						AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   						Issuer: jsii.String("issuer"),
//   						TokenEndpoint: jsii.String("tokenEndpoint"),
//   					},
//   					DiscoveryUrl: jsii.String("discoveryUrl"),
//   				},
//   			},
//   			CognitoConfiguration: &CognitoOAuthConfigurationOutputProperty{
//   				ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   				OauthDiscovery: &OAuthDiscoveryProperty{
//   					AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   						AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   						Issuer: jsii.String("issuer"),
//   						TokenEndpoint: jsii.String("tokenEndpoint"),
//   					},
//   					DiscoveryUrl: jsii.String("discoveryUrl"),
//   				},
//   				OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   					SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   						CredentialProvider: jsii.String("credentialProvider"),
//   						CredentialProviderSelf: credentialProviderSelf,
//   						IamIdentityCenter: iamIdentityCenter,
//   					},
//   					TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   						ActorTokenContent: jsii.String("actorTokenContent"),
//   						ActorTokenScopes: &[]*string{
//   							jsii.String("actorTokenScopes"),
//   						},
//   					},
//   					TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   						NoClient: noClient,
//   						RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   							ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   							ClientId: jsii.String("clientId"),
//   							ClientSecretArn: jsii.String("clientSecretArn"),
//   							ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   							ClientSecretSource: jsii.String("clientSecretSource"),
//   						},
//   					},
//   				},
//   			},
//   			CustomConfiguration: &CustomOAuthConfigurationOutputProperty{
//   				ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   				OauthDiscovery: &OAuthDiscoveryProperty{
//   					AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   						AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   						Issuer: jsii.String("issuer"),
//   						TokenEndpoint: jsii.String("tokenEndpoint"),
//   					},
//   					DiscoveryUrl: jsii.String("discoveryUrl"),
//   				},
//   				OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   					SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   						CredentialProvider: jsii.String("credentialProvider"),
//   						CredentialProviderSelf: credentialProviderSelf,
//   						IamIdentityCenter: iamIdentityCenter,
//   					},
//   					TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   						ActorTokenContent: jsii.String("actorTokenContent"),
//   						ActorTokenScopes: &[]*string{
//   							jsii.String("actorTokenScopes"),
//   						},
//   					},
//   					TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   						NoClient: noClient,
//   						RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   							ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   							ClientId: jsii.String("clientId"),
//   							ClientSecretArn: jsii.String("clientSecretArn"),
//   							ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   							ClientSecretSource: jsii.String("clientSecretSource"),
//   						},
//   					},
//   				},
//   			},
//   			GithubConfiguration: &GithubOAuthConfigurationOutputProperty{
//   				ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   				OauthDiscovery: &OAuthDiscoveryProperty{
//   					AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   						AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   						Issuer: jsii.String("issuer"),
//   						TokenEndpoint: jsii.String("tokenEndpoint"),
//   					},
//   					DiscoveryUrl: jsii.String("discoveryUrl"),
//   				},
//   			},
//   			GoogleConfiguration: &GoogleOAuthConfigurationOutputProperty{
//   				ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   				OauthDiscovery: &OAuthDiscoveryProperty{
//   					AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   						AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   						Issuer: jsii.String("issuer"),
//   						TokenEndpoint: jsii.String("tokenEndpoint"),
//   					},
//   					DiscoveryUrl: jsii.String("discoveryUrl"),
//   				},
//   			},
//   			LinkedinConfiguration: &LinkedinOAuthConfigurationOutputProperty{
//   				ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   				OauthDiscovery: &OAuthDiscoveryProperty{
//   					AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   						AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   						Issuer: jsii.String("issuer"),
//   						TokenEndpoint: jsii.String("tokenEndpoint"),
//   					},
//   					DiscoveryUrl: jsii.String("discoveryUrl"),
//   				},
//   			},
//   			MicrosoftConfiguration: &MicrosoftOAuthConfigurationOutputProperty{
//   				ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   				OauthDiscovery: &OAuthDiscoveryProperty{
//   					AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   						AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   						Issuer: jsii.String("issuer"),
//   						TokenEndpoint: jsii.String("tokenEndpoint"),
//   					},
//   					DiscoveryUrl: jsii.String("discoveryUrl"),
//   				},
//   				OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   					SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   						CredentialProvider: jsii.String("credentialProvider"),
//   						CredentialProviderSelf: credentialProviderSelf,
//   						IamIdentityCenter: iamIdentityCenter,
//   					},
//   					TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   						ActorTokenContent: jsii.String("actorTokenContent"),
//   						ActorTokenScopes: &[]*string{
//   							jsii.String("actorTokenScopes"),
//   						},
//   					},
//   					TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   						NoClient: noClient,
//   						RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   							ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   							ClientId: jsii.String("clientId"),
//   							ClientSecretArn: jsii.String("clientSecretArn"),
//   							ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   							ClientSecretSource: jsii.String("clientSecretSource"),
//   						},
//   					},
//   				},
//   			},
//   			OktaConfiguration: &OktaOAuthConfigurationOutputProperty{
//   				ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   				OauthDiscovery: &OAuthDiscoveryProperty{
//   					AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   						AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   						Issuer: jsii.String("issuer"),
//   						TokenEndpoint: jsii.String("tokenEndpoint"),
//   					},
//   					DiscoveryUrl: jsii.String("discoveryUrl"),
//   				},
//   				OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   					SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   						CredentialProvider: jsii.String("credentialProvider"),
//   						CredentialProviderSelf: credentialProviderSelf,
//   						IamIdentityCenter: iamIdentityCenter,
//   					},
//   					TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   						ActorTokenContent: jsii.String("actorTokenContent"),
//   						ActorTokenScopes: &[]*string{
//   							jsii.String("actorTokenScopes"),
//   						},
//   					},
//   					TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   						NoClient: noClient,
//   						RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   							ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   							ClientId: jsii.String("clientId"),
//   							ClientSecretArn: jsii.String("clientSecretArn"),
//   							ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   							ClientSecretSource: jsii.String("clientSecretSource"),
//   						},
//   					},
//   				},
//   			},
//   			SalesforceConfiguration: &SalesforceOAuthConfigurationOutputProperty{
//   				ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   				OauthDiscovery: &OAuthDiscoveryProperty{
//   					AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   						AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   						Issuer: jsii.String("issuer"),
//   						TokenEndpoint: jsii.String("tokenEndpoint"),
//   					},
//   					DiscoveryUrl: jsii.String("discoveryUrl"),
//   				},
//   				OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   					SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   						CredentialProvider: jsii.String("credentialProvider"),
//   						CredentialProviderSelf: credentialProviderSelf,
//   						IamIdentityCenter: iamIdentityCenter,
//   					},
//   					TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   						ActorTokenContent: jsii.String("actorTokenContent"),
//   						ActorTokenScopes: &[]*string{
//   							jsii.String("actorTokenScopes"),
//   						},
//   					},
//   					TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   						NoClient: noClient,
//   						RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   							ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   							ClientId: jsii.String("clientId"),
//   							ClientSecretArn: jsii.String("clientSecretArn"),
//   							ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   							ClientSecretSource: jsii.String("clientSecretSource"),
//   						},
//   					},
//   				},
//   			},
//   			SlackConfiguration: &SlackOAuthConfigurationOutputProperty{
//   				ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecretArn: jsii.String("clientSecretArn"),
//   					ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   					ClientSecretSource: jsii.String("clientSecretSource"),
//   				},
//   				OauthDiscovery: &OAuthDiscoveryProperty{
//   					AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   						AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   						Issuer: jsii.String("issuer"),
//   						TokenEndpoint: jsii.String("tokenEndpoint"),
//   					},
//   					DiscoveryUrl: jsii.String("discoveryUrl"),
//   				},
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-credentialproviderconfigurationoutput.html
//
type CfnCredentialProviderPropsMixin_CredentialProviderConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-credentialproviderconfigurationoutput.html#cfn-credentialbroker-credentialprovider-credentialproviderconfigurationoutput-apikeyconfiguration
	//
	ApiKeyConfiguration interface{} `field:"optional" json:"apiKeyConfiguration" yaml:"apiKeyConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-credentialproviderconfigurationoutput.html#cfn-credentialbroker-credentialprovider-credentialproviderconfigurationoutput-oauthconfiguration
	//
	OauthConfiguration interface{} `field:"optional" json:"oauthConfiguration" yaml:"oauthConfiguration"`
}

