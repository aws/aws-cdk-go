package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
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
//   		CognitoConfiguration: &CognitoOAuthConfigurationInputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   			CognitoRegion: jsii.String("cognitoRegion"),
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientId: jsii.String("clientId"),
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
//   			UserPoolId: jsii.String("userPoolId"),
//   		},
//   		CustomConfiguration: &CustomOAuthConfigurationInputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   			OauthDiscovery: &OAuthDiscoveryProperty{
//   				AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   					AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   					Issuer: jsii.String("issuer"),
//   					TokenEndpoint: jsii.String("tokenEndpoint"),
//   				},
//   				DiscoveryUrl: jsii.String("discoveryUrl"),
//   			},
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientId: jsii.String("clientId"),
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
//   		GoogleConfiguration: &GoogleOAuthConfigurationInputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   		LinkedinConfiguration: &LinkedinOAuthConfigurationInputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   		MicrosoftConfiguration: &MicrosoftOAuthConfigurationInputProperty{
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientId: jsii.String("clientId"),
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
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   			OktaDomain: jsii.String("oktaDomain"),
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientId: jsii.String("clientId"),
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
//   			ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   			InstanceUrl: jsii.String("instanceUrl"),
//   			OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   				SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   					CredentialProvider: jsii.String("credentialProvider"),
//   					CredentialProviderSelf: credentialProviderSelf,
//   					IamIdentityCenter: iamIdentityCenter,
//   				},
//   				TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   					ActorTokenContent: jsii.String("actorTokenContent"),
//   					ActorTokenScopes: &[]*string{
//   						jsii.String("actorTokenScopes"),
//   					},
//   				},
//   				TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   					NoClient: noClient,
//   					RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   						ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   						ClientId: jsii.String("clientId"),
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
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthcredentialproviderconfigurationinput.html
//
type CfnCredentialProviderPropsMixin_OAuthCredentialProviderConfigurationInputProperty struct {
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

