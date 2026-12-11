package awscredentialbroker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awscredentialbroker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::CredentialBroker::CredentialProviderPool.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//   var serviceManaged interface{}
//
//   cfnCredentialProviderPoolPropsMixin := awscdkcfnpropertymixins.Aws_credentialbroker.NewCfnCredentialProviderPoolPropsMixin(&CfnCredentialProviderPoolMixinProps{
//   	EncryptionConfiguration: &EncryptionConfigurationProperty{
//   		CustomerManaged: &CustomerManagedEncryptionProperty{
//   			KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   		},
//   		ServiceManaged: serviceManaged,
//   	},
//   	IdentityCenterConfiguration: &IdentityCenterConfigurationProperty{
//   		IdcInstanceArn: jsii.String("idcInstanceArn"),
//   	},
//   	Name: jsii.String("name"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-credentialbroker-credentialproviderpool.html
//
type CfnCredentialProviderPoolPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnCredentialProviderPoolMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnCredentialProviderPoolPropsMixin
type jsiiProxy_CfnCredentialProviderPoolPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnCredentialProviderPoolPropsMixin) Props() *CfnCredentialProviderPoolMixinProps {
	var returns *CfnCredentialProviderPoolMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCredentialProviderPoolPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::CredentialBroker::CredentialProviderPool`.
func NewCfnCredentialProviderPoolPropsMixin(props *CfnCredentialProviderPoolMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnCredentialProviderPoolPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnCredentialProviderPoolPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCredentialProviderPoolPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_credentialbroker.CfnCredentialProviderPoolPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::CredentialBroker::CredentialProviderPool`.
func NewCfnCredentialProviderPoolPropsMixin_Override(c CfnCredentialProviderPoolPropsMixin, props *CfnCredentialProviderPoolMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_credentialbroker.CfnCredentialProviderPoolPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnCredentialProviderPoolPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCredentialProviderPoolPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_credentialbroker.CfnCredentialProviderPoolPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCredentialProviderPoolPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_credentialbroker.CfnCredentialProviderPoolPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCredentialProviderPoolPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnCredentialProviderPoolPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

