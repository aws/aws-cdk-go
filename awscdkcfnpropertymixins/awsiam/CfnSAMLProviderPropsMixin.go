package awsiam

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsiam/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an IAM resource that describes an identity provider (IdP) that supports SAML 2.0.
//
// The SAML provider resource that you create with this operation can be used as a principal in an IAM role's trust policy. Such a policy can enable federated users who sign in using the SAML IdP to assume the role. You can create an IAM role that supports Web-based single sign-on (SSO) to the AWS Management Console or one that supports API access to AWS .
//
// When you create the SAML provider resource, you upload a SAML metadata document that you get from your IdP. That document includes the issuer's name, expiration information, and keys that can be used to validate the SAML authentication response (assertions) that the IdP sends. You must generate the metadata document using the identity management software that is used as your organization's IdP.
//
// > This operation requires [Signature Version 4](https://docs.aws.amazon.com/general/latest/gr/signature-version-4.html) .
//
// For more information, see [Enabling SAML 2.0 federated users to access the AWS Management Console](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_providers_enable-console-saml.html) and [About SAML 2.0-based federation](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_providers_saml.html) in the *IAM User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnSAMLProviderPropsMixin := awscdkcfnpropertymixins.Aws_iam.NewCfnSAMLProviderPropsMixin(&CfnSAMLProviderMixinProps{
//   	AddPrivateKey: jsii.String("addPrivateKey"),
//   	AssertionEncryptionMode: jsii.String("assertionEncryptionMode"),
//   	ContextProvider: &ContextProviderProperty{
//   		KeyDefinitionList: &[]interface{}{
//   			&ContextProviderKeyDefinitionProperty{
//   				SourceKey: jsii.String("sourceKey"),
//   				TargetKey: jsii.String("targetKey"),
//   			},
//   		},
//   		SubjectSourceKey: jsii.String("subjectSourceKey"),
//   		SubjectTypeSourceKey: jsii.String("subjectTypeSourceKey"),
//   		SubjectTypeValue: jsii.String("subjectTypeValue"),
//   	},
//   	IdentityCenterInstanceArn: jsii.String("identityCenterInstanceArn"),
//   	Name: jsii.String("name"),
//   	PrivateKeyList: &[]interface{}{
//   		&SAMLPrivateKeyProperty{
//   			KeyId: jsii.String("keyId"),
//   			Timestamp: jsii.String("timestamp"),
//   		},
//   	},
//   	RemovePrivateKey: jsii.String("removePrivateKey"),
//   	SamlMetadataDocument: jsii.String("samlMetadataDocument"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iam-samlprovider.html
//
type CfnSAMLProviderPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnSAMLProviderMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnSAMLProviderPropsMixin
type jsiiProxy_CfnSAMLProviderPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnSAMLProviderPropsMixin) Props() *CfnSAMLProviderMixinProps {
	var returns *CfnSAMLProviderMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSAMLProviderPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::IAM::SAMLProvider`.
func NewCfnSAMLProviderPropsMixin(props *CfnSAMLProviderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnSAMLProviderPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnSAMLProviderPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnSAMLProviderPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iam.CfnSAMLProviderPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::IAM::SAMLProvider`.
func NewCfnSAMLProviderPropsMixin_Override(c CfnSAMLProviderPropsMixin, props *CfnSAMLProviderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iam.CfnSAMLProviderPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnSAMLProviderPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSAMLProviderPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_iam.CfnSAMLProviderPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnSAMLProviderPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_iam.CfnSAMLProviderPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnSAMLProviderPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnSAMLProviderPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

