package awscredentialbroker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnCredentialProvider`.
//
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
//   cfnCredentialProviderProps := &CfnCredentialProviderProps{
//   	CredentialProviderPoolIdentifier: jsii.String("credentialProviderPoolIdentifier"),
//   	Name: jsii.String("name"),
//   	ProviderConfigurationInput: &CredentialProviderConfigurationInputProperty{
//   		ApiKeyConfiguration: &ApiKeyCredentialProviderConfigurationInputProperty{
//   			ApiKeySecretInput: &ApiKeySecretInputProperty{
//   				ApiKey: jsii.String("apiKey"),
//   				ApiKeySecretReference: &SecretReferenceProperty{
//   					JsonKey: jsii.String("jsonKey"),
//   					SecretId: jsii.String("secretId"),
//   				},
//   			},
//   		},
//   		OauthConfiguration: &OAuthCredentialProviderConfigurationInputProperty{
//   			AllowedGrantTypes: &[]*string{
//   				jsii.String("allowedGrantTypes"),
//   			},
//   			AllowedSessionBindingUrls: &[]*string{
//   				jsii.String("allowedSessionBindingUrls"),
//   			},
//   			ProviderEncryptionConfiguration: &ProviderEncryptionConfigurationProperty{
//   				CustomerManaged: &CustomerManagedEncryptionProperty{
//   					KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   				},
//   				InheritFromPool: inheritFromPool,
//   			},
//   			VendorConfigurationInput: &OAuthVendorConfigurationInputProperty{
//   				AtlassianConfiguration: &AtlassianOAuthConfigurationInputProperty{
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   				CognitoConfiguration: &CognitoOAuthConfigurationInputProperty{
//   					UserPoolId: jsii.String("userPoolId"),
//
//   					// the properties below are optional
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   					CognitoRegion: jsii.String("cognitoRegion"),
//   					OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   						SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   							CredentialProvider: jsii.String("credentialProvider"),
//   							CredentialProviderSelf: credentialProviderSelf,
//   							IamIdentityCenter: iamIdentityCenter,
//   						},
//
//   						// the properties below are optional
//   						TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   							ActorTokenContent: jsii.String("actorTokenContent"),
//
//   							// the properties below are optional
//   							ActorTokenScopes: &[]*string{
//   								jsii.String("actorTokenScopes"),
//   							},
//   						},
//   						TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   							NoClient: noClient,
//   							RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   								ClientId: jsii.String("clientId"),
//
//   								// the properties below are optional
//   								ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   								ClientSecret: &ClientSecretInputProperty{
//   									ClientSecret: jsii.String("clientSecret"),
//   									ClientSecretReference: &SecretReferenceProperty{
//   										JsonKey: jsii.String("jsonKey"),
//   										SecretId: jsii.String("secretId"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   				},
//   				CustomConfiguration: &CustomOAuthConfigurationInputProperty{
//   					OauthDiscovery: &OAuthDiscoveryProperty{
//   						AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   							Issuer: jsii.String("issuer"),
//   							TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   							// the properties below are optional
//   							AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   						},
//   						DiscoveryUrl: jsii.String("discoveryUrl"),
//   					},
//
//   					// the properties below are optional
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   					OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   						SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   							CredentialProvider: jsii.String("credentialProvider"),
//   							CredentialProviderSelf: credentialProviderSelf,
//   							IamIdentityCenter: iamIdentityCenter,
//   						},
//
//   						// the properties below are optional
//   						TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   							ActorTokenContent: jsii.String("actorTokenContent"),
//
//   							// the properties below are optional
//   							ActorTokenScopes: &[]*string{
//   								jsii.String("actorTokenScopes"),
//   							},
//   						},
//   						TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   							NoClient: noClient,
//   							RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   								ClientId: jsii.String("clientId"),
//
//   								// the properties below are optional
//   								ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   								ClientSecret: &ClientSecretInputProperty{
//   									ClientSecret: jsii.String("clientSecret"),
//   									ClientSecretReference: &SecretReferenceProperty{
//   										JsonKey: jsii.String("jsonKey"),
//   										SecretId: jsii.String("secretId"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   				},
//   				GithubConfiguration: &GithubOAuthConfigurationInputProperty{
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   				GoogleConfiguration: &GoogleOAuthConfigurationInputProperty{
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   				LinkedinConfiguration: &LinkedinOAuthConfigurationInputProperty{
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   				MicrosoftConfiguration: &MicrosoftOAuthConfigurationInputProperty{
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   					OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   						SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   							CredentialProvider: jsii.String("credentialProvider"),
//   							CredentialProviderSelf: credentialProviderSelf,
//   							IamIdentityCenter: iamIdentityCenter,
//   						},
//
//   						// the properties below are optional
//   						TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   							ActorTokenContent: jsii.String("actorTokenContent"),
//
//   							// the properties below are optional
//   							ActorTokenScopes: &[]*string{
//   								jsii.String("actorTokenScopes"),
//   							},
//   						},
//   						TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   							NoClient: noClient,
//   							RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   								ClientId: jsii.String("clientId"),
//
//   								// the properties below are optional
//   								ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   								ClientSecret: &ClientSecretInputProperty{
//   									ClientSecret: jsii.String("clientSecret"),
//   									ClientSecretReference: &SecretReferenceProperty{
//   										JsonKey: jsii.String("jsonKey"),
//   										SecretId: jsii.String("secretId"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   					TenantId: jsii.String("tenantId"),
//   				},
//   				OktaConfiguration: &OktaOAuthConfigurationInputProperty{
//   					OktaDomain: jsii.String("oktaDomain"),
//
//   					// the properties below are optional
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   					OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   						SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   							CredentialProvider: jsii.String("credentialProvider"),
//   							CredentialProviderSelf: credentialProviderSelf,
//   							IamIdentityCenter: iamIdentityCenter,
//   						},
//
//   						// the properties below are optional
//   						TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   							ActorTokenContent: jsii.String("actorTokenContent"),
//
//   							// the properties below are optional
//   							ActorTokenScopes: &[]*string{
//   								jsii.String("actorTokenScopes"),
//   							},
//   						},
//   						TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   							NoClient: noClient,
//   							RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   								ClientId: jsii.String("clientId"),
//
//   								// the properties below are optional
//   								ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   								ClientSecret: &ClientSecretInputProperty{
//   									ClientSecret: jsii.String("clientSecret"),
//   									ClientSecretReference: &SecretReferenceProperty{
//   										JsonKey: jsii.String("jsonKey"),
//   										SecretId: jsii.String("secretId"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   				},
//   				SalesforceConfiguration: &SalesforceOAuthConfigurationInputProperty{
//   					InstanceUrl: jsii.String("instanceUrl"),
//
//   					// the properties below are optional
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   					OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   						SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   							CredentialProvider: jsii.String("credentialProvider"),
//   							CredentialProviderSelf: credentialProviderSelf,
//   							IamIdentityCenter: iamIdentityCenter,
//   						},
//
//   						// the properties below are optional
//   						TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   							ActorTokenContent: jsii.String("actorTokenContent"),
//
//   							// the properties below are optional
//   							ActorTokenScopes: &[]*string{
//   								jsii.String("actorTokenScopes"),
//   							},
//   						},
//   						TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   							NoClient: noClient,
//   							RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   								ClientId: jsii.String("clientId"),
//
//   								// the properties below are optional
//   								ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   								ClientSecret: &ClientSecretInputProperty{
//   									ClientSecret: jsii.String("clientSecret"),
//   									ClientSecretReference: &SecretReferenceProperty{
//   										JsonKey: jsii.String("jsonKey"),
//   										SecretId: jsii.String("secretId"),
//   									},
//   								},
//   							},
//   						},
//   					},
//   				},
//   				SlackConfiguration: &SlackOAuthConfigurationInputProperty{
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   	},
//
//   	// the properties below are optional
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialprovider.html
//
type CfnCredentialProviderProps struct {
	// Service-generated identifier of a credential provider pool.
	//
	// Opaque and stable for the life of
	// the pool. Accepted anywhere an operation takes a pool identifier, in place of the pool's ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialprovider.html#cfn-credentialbroker-credentialprovider-credentialproviderpoolidentifier
	//
	CredentialProviderPoolIdentifier *string `field:"required" json:"credentialProviderPoolIdentifier" yaml:"credentialProviderPoolIdentifier"`
	// The name of a credential provider.
	//
	// Must be unique among the providers that currently exist in
	// the same pool, and can be changed after creation with UpdateCredentialProvider. A deleted
	// provider's name becomes available for reuse.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialprovider.html#cfn-credentialbroker-credentialprovider-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialprovider.html#cfn-credentialbroker-credentialprovider-providerconfigurationinput
	//
	ProviderConfigurationInput interface{} `field:"required" json:"providerConfigurationInput" yaml:"providerConfigurationInput"`
	// An array of key-value pairs to apply to this resource.
	//
	// You can specify up to 50 tags.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialprovider.html#cfn-credentialbroker-credentialprovider-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

