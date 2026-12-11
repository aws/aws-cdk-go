package awsapiportal

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsapiportal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::APIPortal::DiscoveryConfiguration.
//
// Represents an API discovery configuration that controls how APIs are discovered in the account.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnDiscoveryConfigurationPropsMixin := awscdkcfnpropertymixins.Aws_apiportal.NewCfnDiscoveryConfigurationPropsMixin(&CfnDiscoveryConfigurationMixinProps{
//   	DiscoveryFeatures: &[]*string{
//   		jsii.String("discoveryFeatures"),
//   	},
//   	DiscoverySources: &[]*string{
//   		jsii.String("discoverySources"),
//   	},
//   	ExcludedResources: &[]*string{
//   		jsii.String("excludedResources"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-discoveryconfiguration.html
//
type CfnDiscoveryConfigurationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnDiscoveryConfigurationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnDiscoveryConfigurationPropsMixin
type jsiiProxy_CfnDiscoveryConfigurationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnDiscoveryConfigurationPropsMixin) Props() *CfnDiscoveryConfigurationMixinProps {
	var returns *CfnDiscoveryConfigurationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnDiscoveryConfigurationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::APIPortal::DiscoveryConfiguration`.
func NewCfnDiscoveryConfigurationPropsMixin(props *CfnDiscoveryConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnDiscoveryConfigurationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnDiscoveryConfigurationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnDiscoveryConfigurationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnDiscoveryConfigurationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::APIPortal::DiscoveryConfiguration`.
func NewCfnDiscoveryConfigurationPropsMixin_Override(c CfnDiscoveryConfigurationPropsMixin, props *CfnDiscoveryConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnDiscoveryConfigurationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnDiscoveryConfigurationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnDiscoveryConfigurationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnDiscoveryConfigurationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnDiscoveryConfigurationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnDiscoveryConfigurationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnDiscoveryConfigurationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnDiscoveryConfigurationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

