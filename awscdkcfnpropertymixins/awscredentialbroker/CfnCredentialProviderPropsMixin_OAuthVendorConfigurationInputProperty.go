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
//   oAuthVendorConfigurationInputProperty := &OAuthVendorConfigurationInputProperty{
//   	AtlassianConfiguration: &AtlassianOAuthConfigurationInputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   	CognitoConfiguration: &CognitoOAuthConfigurationInputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   		CognitoRegion: jsii.String("cognitoRegion"),
//   		OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   			SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   				CredentialProvider: jsii.String("credentialProvider"),
//   				CredentialProviderSelf: credentialProviderSelf,
//   				IamIdentityCenter: iamIdentityCenter,
//   			},
//   			TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   				ActorTokenContent: jsii.String("actorTokenContent"),
//   				ActorTokenScopes: &[]*string{
//   					jsii.String("actorTokenScopes"),
//   				},
//   			},
//   			TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   				NoClient: noClient,
//   				RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecret: &ClientSecretInputProperty{
//   						ClientSecret: jsii.String("clientSecret"),
//   						ClientSecretReference: &SecretReferenceProperty{
//   							JsonKey: jsii.String("jsonKey"),
//   							SecretId: jsii.String("secretId"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   		UserPoolId: jsii.String("userPoolId"),
//   	},
//   	CustomConfiguration: &CustomOAuthConfigurationInputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   		OauthDiscovery: &OAuthDiscoveryProperty{
//   			AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   				AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   				Issuer: jsii.String("issuer"),
//   				TokenEndpoint: jsii.String("tokenEndpoint"),
//   			},
//   			DiscoveryUrl: jsii.String("discoveryUrl"),
//   		},
//   		OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   			SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   				CredentialProvider: jsii.String("credentialProvider"),
//   				CredentialProviderSelf: credentialProviderSelf,
//   				IamIdentityCenter: iamIdentityCenter,
//   			},
//   			TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   				ActorTokenContent: jsii.String("actorTokenContent"),
//   				ActorTokenScopes: &[]*string{
//   					jsii.String("actorTokenScopes"),
//   				},
//   			},
//   			TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   				NoClient: noClient,
//   				RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecret: &ClientSecretInputProperty{
//   						ClientSecret: jsii.String("clientSecret"),
//   						ClientSecretReference: &SecretReferenceProperty{
//   							JsonKey: jsii.String("jsonKey"),
//   							SecretId: jsii.String("secretId"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
//   	GithubConfiguration: &GithubOAuthConfigurationInputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   	GoogleConfiguration: &GoogleOAuthConfigurationInputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   	LinkedinConfiguration: &LinkedinOAuthConfigurationInputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   	MicrosoftConfiguration: &MicrosoftOAuthConfigurationInputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   		OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   			SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   				CredentialProvider: jsii.String("credentialProvider"),
//   				CredentialProviderSelf: credentialProviderSelf,
//   				IamIdentityCenter: iamIdentityCenter,
//   			},
//   			TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   				ActorTokenContent: jsii.String("actorTokenContent"),
//   				ActorTokenScopes: &[]*string{
//   					jsii.String("actorTokenScopes"),
//   				},
//   			},
//   			TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   				NoClient: noClient,
//   				RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecret: &ClientSecretInputProperty{
//   						ClientSecret: jsii.String("clientSecret"),
//   						ClientSecretReference: &SecretReferenceProperty{
//   							JsonKey: jsii.String("jsonKey"),
//   							SecretId: jsii.String("secretId"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   		TenantId: jsii.String("tenantId"),
//   	},
//   	OktaConfiguration: &OktaOAuthConfigurationInputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   		OktaDomain: jsii.String("oktaDomain"),
//   		OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   			SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   				CredentialProvider: jsii.String("credentialProvider"),
//   				CredentialProviderSelf: credentialProviderSelf,
//   				IamIdentityCenter: iamIdentityCenter,
//   			},
//   			TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   				ActorTokenContent: jsii.String("actorTokenContent"),
//   				ActorTokenScopes: &[]*string{
//   					jsii.String("actorTokenScopes"),
//   				},
//   			},
//   			TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   				NoClient: noClient,
//   				RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecret: &ClientSecretInputProperty{
//   						ClientSecret: jsii.String("clientSecret"),
//   						ClientSecretReference: &SecretReferenceProperty{
//   							JsonKey: jsii.String("jsonKey"),
//   							SecretId: jsii.String("secretId"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
//   	SalesforceConfiguration: &SalesforceOAuthConfigurationInputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   		InstanceUrl: jsii.String("instanceUrl"),
//   		OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   			SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   				CredentialProvider: jsii.String("credentialProvider"),
//   				CredentialProviderSelf: credentialProviderSelf,
//   				IamIdentityCenter: iamIdentityCenter,
//   			},
//   			TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   				ActorTokenContent: jsii.String("actorTokenContent"),
//   				ActorTokenScopes: &[]*string{
//   					jsii.String("actorTokenScopes"),
//   				},
//   			},
//   			TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   				NoClient: noClient,
//   				RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   					ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   					ClientId: jsii.String("clientId"),
//   					ClientSecret: &ClientSecretInputProperty{
//   						ClientSecret: jsii.String("clientSecret"),
//   						ClientSecretReference: &SecretReferenceProperty{
//   							JsonKey: jsii.String("jsonKey"),
//   							SecretId: jsii.String("secretId"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
//   	SlackConfiguration: &SlackOAuthConfigurationInputProperty{
//   		ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationinput.html
//
type CfnCredentialProviderPropsMixin_OAuthVendorConfigurationInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationinput-atlassianconfiguration
	//
	AtlassianConfiguration interface{} `field:"optional" json:"atlassianConfiguration" yaml:"atlassianConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationinput-cognitoconfiguration
	//
	CognitoConfiguration interface{} `field:"optional" json:"cognitoConfiguration" yaml:"cognitoConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationinput-customconfiguration
	//
	CustomConfiguration interface{} `field:"optional" json:"customConfiguration" yaml:"customConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationinput-githubconfiguration
	//
	GithubConfiguration interface{} `field:"optional" json:"githubConfiguration" yaml:"githubConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationinput-googleconfiguration
	//
	GoogleConfiguration interface{} `field:"optional" json:"googleConfiguration" yaml:"googleConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationinput-linkedinconfiguration
	//
	LinkedinConfiguration interface{} `field:"optional" json:"linkedinConfiguration" yaml:"linkedinConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationinput-microsoftconfiguration
	//
	MicrosoftConfiguration interface{} `field:"optional" json:"microsoftConfiguration" yaml:"microsoftConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationinput-oktaconfiguration
	//
	OktaConfiguration interface{} `field:"optional" json:"oktaConfiguration" yaml:"oktaConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationinput-salesforceconfiguration
	//
	SalesforceConfiguration interface{} `field:"optional" json:"salesforceConfiguration" yaml:"salesforceConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthvendorconfigurationinput.html#cfn-credentialbroker-credentialprovider-oauthvendorconfigurationinput-slackconfiguration
	//
	SlackConfiguration interface{} `field:"optional" json:"slackConfiguration" yaml:"slackConfiguration"`
}

