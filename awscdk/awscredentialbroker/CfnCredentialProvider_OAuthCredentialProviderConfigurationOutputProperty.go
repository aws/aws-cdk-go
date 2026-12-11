package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var credentialProviderSelf interface{}
//   var iamIdentityCenter interface{}
//   var noClient interface{}
//   var serviceManaged interface{}
//
//   oAuthCredentialProviderConfigurationOutputProperty := &OAuthCredentialProviderConfigurationOutputProperty{
//   	AllowedGrantTypes: &[]*string{
//   		jsii.String("allowedGrantTypes"),
//   	},
//
//   	// the properties below are optional
//   	AllowedSessionBindingUrls: &[]*string{
//   		jsii.String("allowedSessionBindingUrls"),
//   	},
//   	CallbackUrls: &[]*string{
//   		jsii.String("callbackUrls"),
//   	},
//   	EncryptionConfiguration: &EncryptionConfigurationProperty{
//   		CustomerManaged: &CustomerManagedEncryptionProperty{
//   			KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   		},
//   		ServiceManaged: serviceManaged,
//   	},
//   	EncryptionSource: jsii.String("encryptionSource"),
//   	IdcInstanceArn: jsii.String("idcInstanceArn"),
//   	IdentityCenterApplicationArn: jsii.String("identityCenterApplicationArn"),
//   	VendorConfigurationOutput: &OAuthVendorConfigurationOutputProperty{
//   		AtlassianConfiguration: &AtlassianOAuthConfigurationOutputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
//   				ClientSecretArn: jsii.String("clientSecretArn"),
//   				ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   				ClientSecretSource: jsii.String("clientSecretSource"),
//   			},
//   			OauthDiscovery: &OAuthDiscoveryProperty{
//   				AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   					Issuer: jsii.String("issuer"),
//   					TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   					// the properties below are optional
//   					AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   		},
//   		CognitoConfiguration: &CognitoOAuthConfigurationOutputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
//   				ClientSecretArn: jsii.String("clientSecretArn"),
//   				ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   				ClientSecretSource: jsii.String("clientSecretSource"),
//   			},
//   			OauthDiscovery: &OAuthDiscoveryProperty{
//   				AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   					Issuer: jsii.String("issuer"),
//   					TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   					// the properties below are optional
//   					AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//
//   				// the properties below are optional
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//
//   					// the properties below are optional
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientId: jsii.String("clientId"),
//   						ClientSecretArn: jsii.String("clientSecretArn"),
//   						ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   						ClientSecretSource: jsii.String("clientSecretSource"),
//   					},
//   				},
//   			},
//   		},
//   		CustomConfiguration: &CustomOAuthConfigurationOutputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
//   				ClientSecretArn: jsii.String("clientSecretArn"),
//   				ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   				ClientSecretSource: jsii.String("clientSecretSource"),
//   			},
//   			OauthDiscovery: &OAuthDiscoveryProperty{
//   				AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   					Issuer: jsii.String("issuer"),
//   					TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   					// the properties below are optional
//   					AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//
//   				// the properties below are optional
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//
//   					// the properties below are optional
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientId: jsii.String("clientId"),
//   						ClientSecretArn: jsii.String("clientSecretArn"),
//   						ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   						ClientSecretSource: jsii.String("clientSecretSource"),
//   					},
//   				},
//   			},
//   		},
//   		GithubConfiguration: &GithubOAuthConfigurationOutputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
//   				ClientSecretArn: jsii.String("clientSecretArn"),
//   				ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   				ClientSecretSource: jsii.String("clientSecretSource"),
//   			},
//   			OauthDiscovery: &OAuthDiscoveryProperty{
//   				AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   					Issuer: jsii.String("issuer"),
//   					TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   					// the properties below are optional
//   					AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   		},
//   		GoogleConfiguration: &GoogleOAuthConfigurationOutputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
//   				ClientSecretArn: jsii.String("clientSecretArn"),
//   				ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   				ClientSecretSource: jsii.String("clientSecretSource"),
//   			},
//   			OauthDiscovery: &OAuthDiscoveryProperty{
//   				AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   					Issuer: jsii.String("issuer"),
//   					TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   					// the properties below are optional
//   					AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   		},
//   		LinkedinConfiguration: &LinkedinOAuthConfigurationOutputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
//   				ClientSecretArn: jsii.String("clientSecretArn"),
//   				ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   				ClientSecretSource: jsii.String("clientSecretSource"),
//   			},
//   			OauthDiscovery: &OAuthDiscoveryProperty{
//   				AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   					Issuer: jsii.String("issuer"),
//   					TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   					// the properties below are optional
//   					AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   		},
//   		MicrosoftConfiguration: &MicrosoftOAuthConfigurationOutputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
//   				ClientSecretArn: jsii.String("clientSecretArn"),
//   				ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   				ClientSecretSource: jsii.String("clientSecretSource"),
//   			},
//   			OauthDiscovery: &OAuthDiscoveryProperty{
//   				AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   					Issuer: jsii.String("issuer"),
//   					TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   					// the properties below are optional
//   					AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//
//   				// the properties below are optional
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//
//   					// the properties below are optional
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientId: jsii.String("clientId"),
//   						ClientSecretArn: jsii.String("clientSecretArn"),
//   						ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   						ClientSecretSource: jsii.String("clientSecretSource"),
//   					},
//   				},
//   			},
//   		},
//   		OktaConfiguration: &OktaOAuthConfigurationOutputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
//   				ClientSecretArn: jsii.String("clientSecretArn"),
//   				ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   				ClientSecretSource: jsii.String("clientSecretSource"),
//   			},
//   			OauthDiscovery: &OAuthDiscoveryProperty{
//   				AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   					Issuer: jsii.String("issuer"),
//   					TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   					// the properties below are optional
//   					AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//
//   				// the properties below are optional
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//
//   					// the properties below are optional
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientId: jsii.String("clientId"),
//   						ClientSecretArn: jsii.String("clientSecretArn"),
//   						ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   						ClientSecretSource: jsii.String("clientSecretSource"),
//   					},
//   				},
//   			},
//   		},
//   		SalesforceConfiguration: &SalesforceOAuthConfigurationOutputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
//   				ClientSecretArn: jsii.String("clientSecretArn"),
//   				ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   				ClientSecretSource: jsii.String("clientSecretSource"),
//   			},
//   			OauthDiscovery: &OAuthDiscoveryProperty{
//   				AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   					Issuer: jsii.String("issuer"),
//   					TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   					// the properties below are optional
//   					AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationOutputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//
//   				// the properties below are optional
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationOutputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//
//   					// the properties below are optional
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationOutputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientId: jsii.String("clientId"),
//   						ClientSecretArn: jsii.String("clientSecretArn"),
//   						ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   						ClientSecretSource: jsii.String("clientSecretSource"),
//   					},
//   				},
//   			},
//   		},
//   		SlackConfiguration: &SlackOAuthConfigurationOutputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   				ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   				ClientId: jsii.String("clientId"),
//   				ClientSecretArn: jsii.String("clientSecretArn"),
//   				ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   				ClientSecretSource: jsii.String("clientSecretSource"),
//   			},
//   			OauthDiscovery: &OAuthDiscoveryProperty{
//   				AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   					Issuer: jsii.String("issuer"),
//   					TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   					// the properties below are optional
//   					AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput.html
//
type CfnCredentialProvider_OAuthCredentialProviderConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput-allowedgranttypes
	//
	AllowedGrantTypes *[]*string `field:"required" json:"allowedGrantTypes" yaml:"allowedGrantTypes"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput-allowedsessionbindingurls
	//
	AllowedSessionBindingUrls *[]*string `field:"optional" json:"allowedSessionBindingUrls" yaml:"allowedSessionBindingUrls"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput-callbackurls
	//
	CallbackUrls *[]*string `field:"optional" json:"callbackUrls" yaml:"callbackUrls"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput-encryptionconfiguration
	//
	EncryptionConfiguration interface{} `field:"optional" json:"encryptionConfiguration" yaml:"encryptionConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput-encryptionsource
	//
	EncryptionSource *string `field:"optional" json:"encryptionSource" yaml:"encryptionSource"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput-idcinstancearn
	//
	IdcInstanceArn *string `field:"optional" json:"idcInstanceArn" yaml:"idcInstanceArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput-identitycenterapplicationarn
	//
	IdentityCenterApplicationArn *string `field:"optional" json:"identityCenterApplicationArn" yaml:"identityCenterApplicationArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationoutput-vendorconfigurationoutput
	//
	VendorConfigurationOutput interface{} `field:"optional" json:"vendorConfigurationOutput" yaml:"vendorConfigurationOutput"`
}

