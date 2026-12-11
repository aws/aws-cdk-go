package awselasticloadbalancingproxy

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awselasticloadbalancingproxy/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::ElasticLoadBalancingProxy::CertificateAssociation.
//
// Associates an AWS Certificate Manager (ACM) certificate with an Elastic Load Balancing for Envoy proxy so the proxy can serve TLS with it. If an earlier association of the same proxy and certificate failed, remove it with DisassociateCertificate before creating it again; while the failed association exists, a create reports the resource as already existing.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnCertificateAssociationPropsMixin := awscdkcfnpropertymixins.Aws_elasticloadbalancingproxy.NewCfnCertificateAssociationPropsMixin(&CfnCertificateAssociationMixinProps{
//   	CertificateArn: jsii.String("certificateArn"),
//   	ProxyArn: jsii.String("proxyArn"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-certificateassociation.html
//
type CfnCertificateAssociationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnCertificateAssociationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnCertificateAssociationPropsMixin
type jsiiProxy_CfnCertificateAssociationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnCertificateAssociationPropsMixin) Props() *CfnCertificateAssociationMixinProps {
	var returns *CfnCertificateAssociationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCertificateAssociationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ElasticLoadBalancingProxy::CertificateAssociation`.
func NewCfnCertificateAssociationPropsMixin(props *CfnCertificateAssociationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnCertificateAssociationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnCertificateAssociationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCertificateAssociationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnCertificateAssociationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ElasticLoadBalancingProxy::CertificateAssociation`.
func NewCfnCertificateAssociationPropsMixin_Override(c CfnCertificateAssociationPropsMixin, props *CfnCertificateAssociationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnCertificateAssociationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnCertificateAssociationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCertificateAssociationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnCertificateAssociationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCertificateAssociationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnCertificateAssociationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCertificateAssociationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnCertificateAssociationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

