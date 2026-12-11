package awscredentialbroker

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterClass(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider",
		reflect.TypeOf((*CfnCredentialProvider)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "addDeletionOverride", GoMethod: "AddDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addDependency", GoMethod: "AddDependency"},
			_jsii_.MemberMethod{JsiiMethod: "addDependsOn", GoMethod: "AddDependsOn"},
			_jsii_.MemberMethod{JsiiMethod: "addMetadata", GoMethod: "AddMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "addOverride", GoMethod: "AddOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyDeletionOverride", GoMethod: "AddPropertyDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyOverride", GoMethod: "AddPropertyOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addResourceDependency", GoMethod: "AddResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "applyCrossStackReferenceStrength", GoMethod: "ApplyCrossStackReferenceStrength"},
			_jsii_.MemberMethod{JsiiMethod: "applyRemovalPolicy", GoMethod: "ApplyRemovalPolicy"},
			_jsii_.MemberProperty{JsiiProperty: "attrCreatedAt", GoGetter: "AttrCreatedAt"},
			_jsii_.MemberProperty{JsiiProperty: "attrCredentialProviderArn", GoGetter: "AttrCredentialProviderArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrCredentialProviderIdentifier", GoGetter: "AttrCredentialProviderIdentifier"},
			_jsii_.MemberProperty{JsiiProperty: "attrProviderConfiguration", GoGetter: "AttrProviderConfiguration"},
			_jsii_.MemberProperty{JsiiProperty: "attrProviderType", GoGetter: "AttrProviderType"},
			_jsii_.MemberProperty{JsiiProperty: "attrStatus", GoGetter: "AttrStatus"},
			_jsii_.MemberProperty{JsiiProperty: "attrUpdatedAt", GoGetter: "AttrUpdatedAt"},
			_jsii_.MemberProperty{JsiiProperty: "cdkTagManager", GoGetter: "CdkTagManager"},
			_jsii_.MemberProperty{JsiiProperty: "cfnOptions", GoGetter: "CfnOptions"},
			_jsii_.MemberProperty{JsiiProperty: "cfnProperties", GoGetter: "CfnProperties"},
			_jsii_.MemberMethod{JsiiMethod: "cfnPropertyName", GoMethod: "CfnPropertyName"},
			_jsii_.MemberProperty{JsiiProperty: "cfnPropertyNames", GoGetter: "CfnPropertyNames"},
			_jsii_.MemberProperty{JsiiProperty: "cfnResourceType", GoGetter: "CfnResourceType"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "credentialProviderPoolIdentifier", GoGetter: "CredentialProviderPoolIdentifier"},
			_jsii_.MemberProperty{JsiiProperty: "credentialProviderRef", GoGetter: "CredentialProviderRef"},
			_jsii_.MemberProperty{JsiiProperty: "env", GoGetter: "Env"},
			_jsii_.MemberMethod{JsiiMethod: "getAtt", GoMethod: "GetAtt"},
			_jsii_.MemberMethod{JsiiMethod: "getMetadata", GoMethod: "GetMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "inspect", GoMethod: "Inspect"},
			_jsii_.MemberProperty{JsiiProperty: "logicalId", GoGetter: "LogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "name", GoGetter: "Name"},
			_jsii_.MemberProperty{JsiiProperty: "node", GoGetter: "Node"},
			_jsii_.MemberMethod{JsiiMethod: "obtainDependencies", GoMethod: "ObtainDependencies"},
			_jsii_.MemberMethod{JsiiMethod: "overrideLogicalId", GoMethod: "OverrideLogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "providerConfigurationInput", GoGetter: "ProviderConfigurationInput"},
			_jsii_.MemberProperty{JsiiProperty: "ref", GoGetter: "Ref"},
			_jsii_.MemberMethod{JsiiMethod: "removeDependency", GoMethod: "RemoveDependency"},
			_jsii_.MemberMethod{JsiiMethod: "removeResourceDependency", GoMethod: "RemoveResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "renderProperties", GoMethod: "RenderProperties"},
			_jsii_.MemberMethod{JsiiMethod: "replaceDependency", GoMethod: "ReplaceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "shouldSynthesize", GoMethod: "ShouldSynthesize"},
			_jsii_.MemberProperty{JsiiProperty: "stack", GoGetter: "Stack"},
			_jsii_.MemberProperty{JsiiProperty: "tags", GoGetter: "Tags"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperites", GoGetter: "UpdatedProperites"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperties", GoGetter: "UpdatedProperties"},
			_jsii_.MemberMethod{JsiiMethod: "validateProperties", GoMethod: "ValidateProperties"},
			_jsii_.MemberMethod{JsiiMethod: "with", GoMethod: "With"},
		},
		func() interface{} {
			j := jsiiProxy_CfnCredentialProvider{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkCfnResource)
			_jsii_.InitJsiiProxy(&j.Type__awscdkIInspectable)
			_jsii_.InitJsiiProxy(&j.Type__interfacesawscredentialbrokerICredentialProviderRef)
			_jsii_.InitJsiiProxy(&j.Type__awscdkITaggableV2)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.ApiKeyCredentialProviderConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_ApiKeyCredentialProviderConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.ApiKeyCredentialProviderConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_ApiKeyCredentialProviderConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.ApiKeySecretInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_ApiKeySecretInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.ApiKeySecretOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_ApiKeySecretOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.AtlassianOAuthConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_AtlassianOAuthConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.AtlassianOAuthConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_AtlassianOAuthConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.AuthorizationServerMetadataProperty",
		reflect.TypeOf((*CfnCredentialProvider_AuthorizationServerMetadataProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.ClientAuthenticationConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_ClientAuthenticationConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.ClientAuthenticationConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_ClientAuthenticationConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.ClientSecretInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_ClientSecretInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.CognitoOAuthConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_CognitoOAuthConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.CognitoOAuthConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_CognitoOAuthConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.CredentialProviderConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_CredentialProviderConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.CredentialProviderConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_CredentialProviderConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.CustomOAuthConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_CustomOAuthConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.CustomOAuthConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_CustomOAuthConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.CustomerManagedEncryptionProperty",
		reflect.TypeOf((*CfnCredentialProvider_CustomerManagedEncryptionProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.EncryptionConfigurationProperty",
		reflect.TypeOf((*CfnCredentialProvider_EncryptionConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.GithubOAuthConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_GithubOAuthConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.GithubOAuthConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_GithubOAuthConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.GoogleOAuthConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_GoogleOAuthConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.GoogleOAuthConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_GoogleOAuthConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.LinkedinOAuthConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_LinkedinOAuthConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.LinkedinOAuthConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_LinkedinOAuthConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.MicrosoftOAuthConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_MicrosoftOAuthConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.MicrosoftOAuthConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_MicrosoftOAuthConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.OAuthCredentialProviderConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_OAuthCredentialProviderConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.OAuthCredentialProviderConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_OAuthCredentialProviderConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.OAuthDiscoveryProperty",
		reflect.TypeOf((*CfnCredentialProvider_OAuthDiscoveryProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.OAuthVendorConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_OAuthVendorConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.OAuthVendorConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_OAuthVendorConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.OktaOAuthConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_OktaOAuthConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.OktaOAuthConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_OktaOAuthConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.OnBehalfOfTokenExchangeConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_OnBehalfOfTokenExchangeConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.OnBehalfOfTokenExchangeConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_OnBehalfOfTokenExchangeConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.ProviderEncryptionConfigurationProperty",
		reflect.TypeOf((*CfnCredentialProvider_ProviderEncryptionConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.SalesforceOAuthConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_SalesforceOAuthConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.SalesforceOAuthConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_SalesforceOAuthConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.SecretReferenceProperty",
		reflect.TypeOf((*CfnCredentialProvider_SecretReferenceProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.SlackOAuthConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_SlackOAuthConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.SlackOAuthConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_SlackOAuthConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.SubjectTokenSourceConfigurationProperty",
		reflect.TypeOf((*CfnCredentialProvider_SubjectTokenSourceConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.TokenExchangeActorConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_TokenExchangeActorConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.TokenExchangeActorConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_TokenExchangeActorConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.TokenExchangeRequesterConfigurationInputProperty",
		reflect.TypeOf((*CfnCredentialProvider_TokenExchangeRequesterConfigurationInputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProvider.TokenExchangeRequesterConfigurationOutputProperty",
		reflect.TypeOf((*CfnCredentialProvider_TokenExchangeRequesterConfigurationOutputProperty)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProviderPool",
		reflect.TypeOf((*CfnCredentialProviderPool)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "addDeletionOverride", GoMethod: "AddDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addDependency", GoMethod: "AddDependency"},
			_jsii_.MemberMethod{JsiiMethod: "addDependsOn", GoMethod: "AddDependsOn"},
			_jsii_.MemberMethod{JsiiMethod: "addMetadata", GoMethod: "AddMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "addOverride", GoMethod: "AddOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyDeletionOverride", GoMethod: "AddPropertyDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyOverride", GoMethod: "AddPropertyOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addResourceDependency", GoMethod: "AddResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "applyCrossStackReferenceStrength", GoMethod: "ApplyCrossStackReferenceStrength"},
			_jsii_.MemberMethod{JsiiMethod: "applyRemovalPolicy", GoMethod: "ApplyRemovalPolicy"},
			_jsii_.MemberProperty{JsiiProperty: "attrCreatedAt", GoGetter: "AttrCreatedAt"},
			_jsii_.MemberProperty{JsiiProperty: "attrCredentialProviderPoolArn", GoGetter: "AttrCredentialProviderPoolArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrCredentialProviderPoolIdentifier", GoGetter: "AttrCredentialProviderPoolIdentifier"},
			_jsii_.MemberProperty{JsiiProperty: "attrIdentityCenterApplicationArn", GoGetter: "AttrIdentityCenterApplicationArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrStatus", GoGetter: "AttrStatus"},
			_jsii_.MemberProperty{JsiiProperty: "attrUpdatedAt", GoGetter: "AttrUpdatedAt"},
			_jsii_.MemberProperty{JsiiProperty: "cdkTagManager", GoGetter: "CdkTagManager"},
			_jsii_.MemberProperty{JsiiProperty: "cfnOptions", GoGetter: "CfnOptions"},
			_jsii_.MemberProperty{JsiiProperty: "cfnProperties", GoGetter: "CfnProperties"},
			_jsii_.MemberMethod{JsiiMethod: "cfnPropertyName", GoMethod: "CfnPropertyName"},
			_jsii_.MemberProperty{JsiiProperty: "cfnPropertyNames", GoGetter: "CfnPropertyNames"},
			_jsii_.MemberProperty{JsiiProperty: "cfnResourceType", GoGetter: "CfnResourceType"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "credentialProviderPoolRef", GoGetter: "CredentialProviderPoolRef"},
			_jsii_.MemberProperty{JsiiProperty: "encryptionConfiguration", GoGetter: "EncryptionConfiguration"},
			_jsii_.MemberProperty{JsiiProperty: "env", GoGetter: "Env"},
			_jsii_.MemberMethod{JsiiMethod: "getAtt", GoMethod: "GetAtt"},
			_jsii_.MemberMethod{JsiiMethod: "getMetadata", GoMethod: "GetMetadata"},
			_jsii_.MemberProperty{JsiiProperty: "identityCenterConfiguration", GoGetter: "IdentityCenterConfiguration"},
			_jsii_.MemberMethod{JsiiMethod: "inspect", GoMethod: "Inspect"},
			_jsii_.MemberProperty{JsiiProperty: "logicalId", GoGetter: "LogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "name", GoGetter: "Name"},
			_jsii_.MemberProperty{JsiiProperty: "node", GoGetter: "Node"},
			_jsii_.MemberMethod{JsiiMethod: "obtainDependencies", GoMethod: "ObtainDependencies"},
			_jsii_.MemberMethod{JsiiMethod: "overrideLogicalId", GoMethod: "OverrideLogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "ref", GoGetter: "Ref"},
			_jsii_.MemberMethod{JsiiMethod: "removeDependency", GoMethod: "RemoveDependency"},
			_jsii_.MemberMethod{JsiiMethod: "removeResourceDependency", GoMethod: "RemoveResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "renderProperties", GoMethod: "RenderProperties"},
			_jsii_.MemberMethod{JsiiMethod: "replaceDependency", GoMethod: "ReplaceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "shouldSynthesize", GoMethod: "ShouldSynthesize"},
			_jsii_.MemberProperty{JsiiProperty: "stack", GoGetter: "Stack"},
			_jsii_.MemberProperty{JsiiProperty: "tags", GoGetter: "Tags"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperites", GoGetter: "UpdatedProperites"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperties", GoGetter: "UpdatedProperties"},
			_jsii_.MemberMethod{JsiiMethod: "validateProperties", GoMethod: "ValidateProperties"},
			_jsii_.MemberMethod{JsiiMethod: "with", GoMethod: "With"},
		},
		func() interface{} {
			j := jsiiProxy_CfnCredentialProviderPool{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkCfnResource)
			_jsii_.InitJsiiProxy(&j.Type__awscdkIInspectable)
			_jsii_.InitJsiiProxy(&j.Type__interfacesawscredentialbrokerICredentialProviderPoolRef)
			_jsii_.InitJsiiProxy(&j.Type__awscdkITaggableV2)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProviderPool.CustomerManagedEncryptionProperty",
		reflect.TypeOf((*CfnCredentialProviderPool_CustomerManagedEncryptionProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProviderPool.EncryptionConfigurationProperty",
		reflect.TypeOf((*CfnCredentialProviderPool_EncryptionConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProviderPool.IdentityCenterConfigurationProperty",
		reflect.TypeOf((*CfnCredentialProviderPool_IdentityCenterConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProviderPoolProps",
		reflect.TypeOf((*CfnCredentialProviderPoolProps)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_credentialbroker.CfnCredentialProviderProps",
		reflect.TypeOf((*CfnCredentialProviderProps)(nil)).Elem(),
	)
}
