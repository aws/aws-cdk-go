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
//   salesforceOAuthConfigurationInputProperty := &SalesforceOAuthConfigurationInputProperty{
//   	InstanceUrl: jsii.String("instanceUrl"),
//
//   	// the properties below are optional
//   	ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
//   		ClientId: jsii.String("clientId"),
//
//   		// the properties below are optional
//   		ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   		ClientSecret: &ClientSecretInputProperty{
//   			ClientSecret: jsii.String("clientSecret"),
//   			ClientSecretReference: &SecretReferenceProperty{
//   				JsonKey: jsii.String("jsonKey"),
//   				SecretId: jsii.String("secretId"),
//   			},
//   		},
//   	},
//   	OnBehalfOfTokenExchangeConfiguration: &OnBehalfOfTokenExchangeConfigurationInputProperty{
//   		SubjectTokenSource: &SubjectTokenSourceConfigurationProperty{
//   			CredentialProvider: jsii.String("credentialProvider"),
//   			CredentialProviderSelf: credentialProviderSelf,
//   			IamIdentityCenter: iamIdentityCenter,
//   		},
//
//   		// the properties below are optional
//   		TokenExchangeActorConfiguration: &TokenExchangeActorConfigurationInputProperty{
//   			ActorTokenContent: jsii.String("actorTokenContent"),
//
//   			// the properties below are optional
//   			ActorTokenScopes: &[]*string{
//   				jsii.String("actorTokenScopes"),
//   			},
//   		},
//   		TokenExchangeRequesterConfiguration: &TokenExchangeRequesterConfigurationInputProperty{
//   			NoClient: noClient,
//   			RequesterClientAuthenticationConfiguration: &ClientAuthenticationConfigurationInputProperty{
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-salesforceoauthconfigurationinput.html
//
type CfnCredentialProvider_SalesforceOAuthConfigurationInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-salesforceoauthconfigurationinput.html#cfn-credentialbroker-credentialprovider-salesforceoauthconfigurationinput-instanceurl
	//
	InstanceUrl *string `field:"required" json:"instanceUrl" yaml:"instanceUrl"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-salesforceoauthconfigurationinput.html#cfn-credentialbroker-credentialprovider-salesforceoauthconfigurationinput-clientauthenticationconfiguration
	//
	ClientAuthenticationConfiguration interface{} `field:"optional" json:"clientAuthenticationConfiguration" yaml:"clientAuthenticationConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-salesforceoauthconfigurationinput.html#cfn-credentialbroker-credentialprovider-salesforceoauthconfigurationinput-onbehalfoftokenexchangeconfiguration
	//
	OnBehalfOfTokenExchangeConfiguration interface{} `field:"optional" json:"onBehalfOfTokenExchangeConfiguration" yaml:"onBehalfOfTokenExchangeConfiguration"`
}

