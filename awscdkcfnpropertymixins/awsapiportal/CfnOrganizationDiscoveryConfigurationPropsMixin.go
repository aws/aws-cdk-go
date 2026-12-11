package awsapiportal

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsapiportal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::APIPortal::OrganizationDiscoveryConfiguration.
//
// Organization-wide singleton that configures API discovery across an organization.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnOrganizationDiscoveryConfigurationPropsMixin := awscdkcfnpropertymixins.Aws_apiportal.NewCfnOrganizationDiscoveryConfigurationPropsMixin(&CfnOrganizationDiscoveryConfigurationMixinProps{
//   	DiscoveryFeatures: &[]*string{
//   		jsii.String("discoveryFeatures"),
//   	},
//   	DiscoveryFilters: &DiscoveryFiltersProperty{
//   		ExclusionFilters: &ExclusionFiltersProperty{
//   			AccountIds: &[]*string{
//   				jsii.String("accountIds"),
//   			},
//   			OrganizationalUnitIds: &[]*string{
//   				jsii.String("organizationalUnitIds"),
//   			},
//   			ResourceArns: &[]*string{
//   				jsii.String("resourceArns"),
//   			},
//   		},
//   		InclusionFilters: &InclusionFiltersProperty{
//   			AccountIds: &[]*string{
//   				jsii.String("accountIds"),
//   			},
//   			OrganizationalUnitIds: &[]*string{
//   				jsii.String("organizationalUnitIds"),
//   			},
//   		},
//   	},
//   	DiscoverySources: &[]*string{
//   		jsii.String("discoverySources"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-organizationdiscoveryconfiguration.html
//
type CfnOrganizationDiscoveryConfigurationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnOrganizationDiscoveryConfigurationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnOrganizationDiscoveryConfigurationPropsMixin
type jsiiProxy_CfnOrganizationDiscoveryConfigurationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnOrganizationDiscoveryConfigurationPropsMixin) Props() *CfnOrganizationDiscoveryConfigurationMixinProps {
	var returns *CfnOrganizationDiscoveryConfigurationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnOrganizationDiscoveryConfigurationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::APIPortal::OrganizationDiscoveryConfiguration`.
func NewCfnOrganizationDiscoveryConfigurationPropsMixin(props *CfnOrganizationDiscoveryConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnOrganizationDiscoveryConfigurationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnOrganizationDiscoveryConfigurationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnOrganizationDiscoveryConfigurationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnOrganizationDiscoveryConfigurationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::APIPortal::OrganizationDiscoveryConfiguration`.
func NewCfnOrganizationDiscoveryConfigurationPropsMixin_Override(c CfnOrganizationDiscoveryConfigurationPropsMixin, props *CfnOrganizationDiscoveryConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnOrganizationDiscoveryConfigurationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnOrganizationDiscoveryConfigurationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnOrganizationDiscoveryConfigurationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnOrganizationDiscoveryConfigurationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnOrganizationDiscoveryConfigurationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnOrganizationDiscoveryConfigurationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnOrganizationDiscoveryConfigurationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnOrganizationDiscoveryConfigurationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

