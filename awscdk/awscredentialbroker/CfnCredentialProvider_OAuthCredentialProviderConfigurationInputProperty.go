package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var credentialProviderSelf interface{}
//   var iamIdentityCenter interface{}
//   var inheritFromPool interface{}
//   var noClient interface{}
//
//   oAuthCredentialProviderConfigurationInputProperty := &OAuthCredentialProviderConfigurationInputProperty{
//   	AllowedGrantTypes: &[]*string{
//   		jsii.String("allowedGrantTypes"),
//   	},
//   	AllowedSessionBindingUrls: &[]*string{
//   		jsii.String("allowedSessionBindingUrls"),
//   	},
//   	ProviderEncryptionConfiguration: &ProviderEncryptionConfigurationProperty{
//   		CustomerManaged: &CustomerManagedEncryptionProperty{
//   			KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   		},
//   		InheritFromPool: inheritFromPool,
//   	},
//   	VendorConfigurationInput: &OAuthVendorConfigurationInputProperty{
//   		AtlassianConfiguration: &AtlassianOAuthConfigurationInputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   		CognitoConfiguration: &CognitoOAuthConfigurationInputProperty{
//   			UserPoolId: jsii.String("userPoolId"),
//
//   			// the properties below are optional
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   			CognitoRegion: jsii.String("cognitoRegion"),
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//
//   				// the properties below are optional
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//
//   					// the properties below are optional
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   						ClientId: jsii.String("clientId"),
//
//   						// the properties below are optional
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientSecret: &ClientSecretInputProperty{
//   							ClientSecret: jsii.String("clientSecret"),
//   							ClientSecretReference: &SecretReferenceProperty{
//   								JsonKey: jsii.String("jsonKey"),
//   								SecretId: jsii.String("secretId"),
//   							},
//   						},
//   					},
//   				},
//   			},
//   		},
//   		CustomConfiguration: &CustomOAuthConfigurationInputProperty{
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
//
//   			// the properties below are optional
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//
//   				// the properties below are optional
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//
//   					// the properties below are optional
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   						ClientId: jsii.String("clientId"),
//
//   						// the properties below are optional
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientSecret: &ClientSecretInputProperty{
//   							ClientSecret: jsii.String("clientSecret"),
//   							ClientSecretReference: &SecretReferenceProperty{
//   								JsonKey: jsii.String("jsonKey"),
//   								SecretId: jsii.String("secretId"),
//   							},
//   						},
//   					},
//   				},
//   			},
//   		},
//   		GithubConfiguration: &GithubOAuthConfigurationInputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   		GoogleConfiguration: &GoogleOAuthConfigurationInputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   		LinkedinConfiguration: &LinkedinOAuthConfigurationInputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   		MicrosoftConfiguration: &MicrosoftOAuthConfigurationInputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//
//   				// the properties below are optional
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//
//   					// the properties below are optional
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   						ClientId: jsii.String("clientId"),
//
//   						// the properties below are optional
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientSecret: &ClientSecretInputProperty{
//   							ClientSecret: jsii.String("clientSecret"),
//   							ClientSecretReference: &SecretReferenceProperty{
//   								JsonKey: jsii.String("jsonKey"),
//   								SecretId: jsii.String("secretId"),
//   							},
//   						},
//   					},
//   				},
//   			},
//   			TenantId: jsii.String("tenantId"),
//   		},
//   		OktaConfiguration: &OktaOAuthConfigurationInputProperty{
//   			OktaDomain: jsii.String("oktaDomain"),
//
//   			// the properties below are optional
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//
//   				// the properties below are optional
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//
//   					// the properties below are optional
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   						ClientId: jsii.String("clientId"),
//
//   						// the properties below are optional
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientSecret: &ClientSecretInputProperty{
//   							ClientSecret: jsii.String("clientSecret"),
//   							ClientSecretReference: &SecretReferenceProperty{
//   								JsonKey: jsii.String("jsonKey"),
//   								SecretId: jsii.String("secretId"),
//   							},
//   						},
//   					},
//   				},
//   			},
//   		},
//   		SalesforceConfiguration: &SalesforceOAuthConfigurationInputProperty{
//   			InstanceUrl: jsii.String("instanceUrl"),
//
//   			// the properties below are optional
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//
//   				// the properties below are optional
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//
//   					// the properties below are optional
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   						ClientId: jsii.String("clientId"),
//
//   						// the properties below are optional
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientSecret: &ClientSecretInputProperty{
//   							ClientSecret: jsii.String("clientSecret"),
//   							ClientSecretReference: &SecretReferenceProperty{
//   								JsonKey: jsii.String("jsonKey"),
//   								SecretId: jsii.String("secretId"),
//   							},
//   						},
//   					},
//   				},
//   			},
//   		},
//   		SlackConfiguration: &SlackOAuthConfigurationInputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationinput.html
//
type CfnCredentialProvider_OAuthCredentialProviderConfigurationInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationinput-allowedgranttypes
	//
	AllowedGrantTypes *[]*string `field:"optional" json:"allowedGrantTypes" yaml:"allowedGrantTypes"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationinput-allowedsessionbindingurls
	//
	AllowedSessionBindingUrls *[]*string `field:"optional" json:"allowedSessionBindingUrls" yaml:"allowedSessionBindingUrls"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationinput-providerencryptionconfiguration
	//
	ProviderEncryptionConfiguration interface{} `field:"optional" json:"providerEncryptionConfiguration" yaml:"providerEncryptionConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationinput-vendorconfigurationinput
	//
	VendorConfigurationInput interface{} `field:"optional" json:"vendorConfigurationInput" yaml:"vendorConfigurationInput"`
}

