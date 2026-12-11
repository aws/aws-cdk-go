package awsinspectorv2

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsinspectorv2/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a scan configuration for code security scanning.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnCodeSecurityScanConfigurationPropsMixin := awscdkcfnpropertymixins.Aws_inspectorv2.NewCfnCodeSecurityScanConfigurationPropsMixin(&CfnCodeSecurityScanConfigurationMixinProps{
//   	Configuration: &CodeSecurityScanConfigurationProperty{
//   		ContinuousIntegrationScanConfiguration: &ContinuousIntegrationScanConfigurationProperty{
//   			SupportedEvents: &[]*string{
//   				jsii.String("supportedEvents"),
//   			},
//   		},
//   		PeriodicScanConfiguration: &PeriodicScanConfigurationProperty{
//   			Frequency: jsii.String("frequency"),
//   			FrequencyExpression: jsii.String("frequencyExpression"),
//   		},
//   		RuleSetCategories: &[]*string{
//   			jsii.String("ruleSetCategories"),
//   		},
//   	},
//   	Level: jsii.String("level"),
//   	Name: jsii.String("name"),
//   	ScopeSettings: &ScopeSettingsProperty{
//   		ProjectSelectionScope: jsii.String("projectSelectionScope"),
//   	},
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-inspectorv2-codesecurityscanconfiguration.html
//
type CfnCodeSecurityScanConfigurationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnCodeSecurityScanConfigurationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnCodeSecurityScanConfigurationPropsMixin
type jsiiProxy_CfnCodeSecurityScanConfigurationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnCodeSecurityScanConfigurationPropsMixin) Props() *CfnCodeSecurityScanConfigurationMixinProps {
	var returns *CfnCodeSecurityScanConfigurationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCodeSecurityScanConfigurationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::InspectorV2::CodeSecurityScanConfiguration`.
func NewCfnCodeSecurityScanConfigurationPropsMixin(props *CfnCodeSecurityScanConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnCodeSecurityScanConfigurationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnCodeSecurityScanConfigurationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCodeSecurityScanConfigurationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCodeSecurityScanConfigurationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::InspectorV2::CodeSecurityScanConfiguration`.
func NewCfnCodeSecurityScanConfigurationPropsMixin_Override(c CfnCodeSecurityScanConfigurationPropsMixin, props *CfnCodeSecurityScanConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCodeSecurityScanConfigurationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnCodeSecurityScanConfigurationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCodeSecurityScanConfigurationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCodeSecurityScanConfigurationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCodeSecurityScanConfigurationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCodeSecurityScanConfigurationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCodeSecurityScanConfigurationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnCodeSecurityScanConfigurationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

