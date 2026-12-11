package awselasticloadbalancingproxy

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awselasticloadbalancingproxy/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource type definition for AWS::ElasticLoadBalancingProxy::Proxy.
//
// An Elastic Load Balancing for Envoy proxy is a fully managed, scalable Envoy proxy fleet that AWS provisions and operates in your VPC.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnProxyPropsMixin := awscdkcfnpropertymixins.Aws_elasticloadbalancingproxy.NewCfnProxyPropsMixin(&CfnProxyMixinProps{
//   	Attributes: &[]interface{}{
//   		&AttributeProperty{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	ConfigurationArchive: &ConfigurationArchiveProperty{
//   		ConfigurationBytes: jsii.String("configurationBytes"),
//   	},
//   	ConfigurationFile: &ConfigurationFileProperty{
//   		ConfigurationBytes: jsii.String("configurationBytes"),
//   	},
//   	CustomerKmsKeyArn: jsii.String("customerKmsKeyArn"),
//   	IpAddressingConfiguration: &IpAddressingConfigurationProperty{
//   		Ipv4Addressability: jsii.String("ipv4Addressability"),
//   		Ipv6Addressability: jsii.String("ipv6Addressability"),
//   	},
//   	Name: jsii.String("name"),
//   	ProxyVersion: jsii.String("proxyVersion"),
//   	RoleArn: jsii.String("roleArn"),
//   	SecurityGroups: &[]*string{
//   		jsii.String("securityGroups"),
//   	},
//   	Subnets: &[]*string{
//   		jsii.String("subnets"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	Type: jsii.String("type"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-proxy.html
//
type CfnProxyPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnProxyMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnProxyPropsMixin
type jsiiProxy_CfnProxyPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnProxyPropsMixin) Props() *CfnProxyMixinProps {
	var returns *CfnProxyMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProxyPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ElasticLoadBalancingProxy::Proxy`.
func NewCfnProxyPropsMixin(props *CfnProxyMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnProxyPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnProxyPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnProxyPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ElasticLoadBalancingProxy::Proxy`.
func NewCfnProxyPropsMixin_Override(c CfnProxyPropsMixin, props *CfnProxyMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnProxyPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnProxyPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnProxyPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnProxyPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnProxyPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

