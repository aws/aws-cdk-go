package awscredentialbroker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awscredentialbroker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::CredentialBroker::CredentialProvider.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var credentialProviderSelf interface{}
//   var iamIdentityCenter interface{}
//   var inheritFromPool interface{}
//   var mergeStrategy IMergeStrategy
//   var noClient interface{}
//
//   cfnCredentialProviderPropsMixin := awscdkcfnpropertymixins.Aws_credentialbroker.NewCfnCredentialProviderPropsMixin(&CfnCredentialProviderMixinProps{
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
//   				CognitoConfiguration: &CognitoOAuthConfigurationInputProperty{
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   					CognitoRegion: jsii.String("cognitoRegion"),
//   					OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   						SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   							CredentialProvider: jsii.String("credentialProvider"),
//   							CredentialProviderSelf: credentialProviderSelf,
//   							IamIdentityCenter: iamIdentityCenter,
//   						},
//   						TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   							ActorTokenContent: jsii.String("actorTokenContent"),
//   							ActorTokenScopes: &[]*string{
//   								jsii.String("actorTokenScopes"),
//   							},
//   						},
//   						TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   							NoClient: noClient,
//   							RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   								ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   								ClientId: jsii.String("clientId"),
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
//   					UserPoolId: jsii.String("userPoolId"),
//   				},
//   				CustomConfiguration: &CustomOAuthConfigurationInputProperty{
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   					OauthDiscovery: &OAuthDiscoveryProperty{
//   						AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   							AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   							Issuer: jsii.String("issuer"),
//   							TokenEndpoint: jsii.String("tokenEndpoint"),
//   						},
//   						DiscoveryUrl: jsii.String("discoveryUrl"),
//   					},
//   					OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   						SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   							CredentialProvider: jsii.String("credentialProvider"),
//   							CredentialProviderSelf: credentialProviderSelf,
//   							IamIdentityCenter: iamIdentityCenter,
//   						},
//   						TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   							ActorTokenContent: jsii.String("actorTokenContent"),
//   							ActorTokenScopes: &[]*string{
//   								jsii.String("actorTokenScopes"),
//   							},
//   						},
//   						TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   							NoClient: noClient,
//   							RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   								ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   								ClientId: jsii.String("clientId"),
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
//   				GoogleConfiguration: &GoogleOAuthConfigurationInputProperty{
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   				LinkedinConfiguration: &LinkedinOAuthConfigurationInputProperty{
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   				MicrosoftConfiguration: &MicrosoftOAuthConfigurationInputProperty{
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   					OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   						SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   							CredentialProvider: jsii.String("credentialProvider"),
//   							CredentialProviderSelf: credentialProviderSelf,
//   							IamIdentityCenter: iamIdentityCenter,
//   						},
//   						TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   							ActorTokenContent: jsii.String("actorTokenContent"),
//   							ActorTokenScopes: &[]*string{
//   								jsii.String("actorTokenScopes"),
//   							},
//   						},
//   						TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   							NoClient: noClient,
//   							RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   								ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   								ClientId: jsii.String("clientId"),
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
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   					OktaDomain: jsii.String("oktaDomain"),
//   					OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   						SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   							CredentialProvider: jsii.String("credentialProvider"),
//   							CredentialProviderSelf: credentialProviderSelf,
//   							IamIdentityCenter: iamIdentityCenter,
//   						},
//   						TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   							ActorTokenContent: jsii.String("actorTokenContent"),
//   							ActorTokenScopes: &[]*string{
//   								jsii.String("actorTokenScopes"),
//   							},
//   						},
//   						TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   							NoClient: noClient,
//   							RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   								ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   								ClientId: jsii.String("clientId"),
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
//   					ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
//   					InstanceUrl: jsii.String("instanceUrl"),
//   					OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   						SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   							CredentialProvider: jsii.String("credentialProvider"),
//   							CredentialProviderSelf: credentialProviderSelf,
//   							IamIdentityCenter: iamIdentityCenter,
//   						},
//   						TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   							ActorTokenContent: jsii.String("actorTokenContent"),
//   							ActorTokenScopes: &[]*string{
//   								jsii.String("actorTokenScopes"),
//   							},
//   						},
//   						TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   							NoClient: noClient,
//   							RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   								ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   								ClientId: jsii.String("clientId"),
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
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialprovider.html
//
type CfnCredentialProviderPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnCredentialProviderMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnCredentialProviderPropsMixin
type jsiiProxy_CfnCredentialProviderPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnCredentialProviderPropsMixin) Props() *CfnCredentialProviderMixinProps {
	var returns *CfnCredentialProviderMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCredentialProviderPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::CredentialBroker::CredentialProvider`.
func NewCfnCredentialProviderPropsMixin(props *CfnCredentialProviderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnCredentialProviderPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnCredentialProviderPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCredentialProviderPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_credentialbroker.CfnCredentialProviderPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::CredentialBroker::CredentialProvider`.
func NewCfnCredentialProviderPropsMixin_Override(c CfnCredentialProviderPropsMixin, props *CfnCredentialProviderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_credentialbroker.CfnCredentialProviderPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnCredentialProviderPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCredentialProviderPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_credentialbroker.CfnCredentialProviderPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCredentialProviderPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_credentialbroker.CfnCredentialProviderPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCredentialProviderPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnCredentialProviderPropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

