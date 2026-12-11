package awsinspectorv2

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsinspectorv2/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The CIS scan configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//   var oneTime interface{}
//
//   cfnCisScanConfigurationPropsMixin := awscdkcfnpropertymixins.Aws_inspectorv2.NewCfnCisScanConfigurationPropsMixin(&CfnCisScanConfigurationMixinProps{
//   	ScanName: jsii.String("scanName"),
//   	Schedule: &ScheduleProperty{
//   		Daily: &DailyScheduleProperty{
//   			StartTime: &TimeProperty{
//   				TimeOfDay: jsii.String("timeOfDay"),
//   				TimeZone: jsii.String("timeZone"),
//   			},
//   		},
//   		Monthly: &MonthlyScheduleProperty{
//   			Day: jsii.String("day"),
//   			StartTime: &TimeProperty{
//   				TimeOfDay: jsii.String("timeOfDay"),
//   				TimeZone: jsii.String("timeZone"),
//   			},
//   		},
//   		OneTime: oneTime,
//   		Weekly: &WeeklyScheduleProperty{
//   			Days: &[]*string{
//   				jsii.String("days"),
//   			},
//   			StartTime: &TimeProperty{
//   				TimeOfDay: jsii.String("timeOfDay"),
//   				TimeZone: jsii.String("timeZone"),
//   			},
//   		},
//   	},
//   	SecurityLevel: jsii.String("securityLevel"),
//   	Tags: map[string]*string{
//   		"tagsKey": jsii.String("tags"),
//   	},
//   	Targets: &CisTargetsProperty{
//   		AccountIds: &[]*string{
//   			jsii.String("accountIds"),
//   		},
//   		TargetResourceTags: map[string][]*string{
//   			"targetResourceTagsKey": []*string{
//   				jsii.String("targetResourceTags"),
//   			},
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-inspectorv2-cisscanconfiguration.html
//
type CfnCisScanConfigurationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnCisScanConfigurationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnCisScanConfigurationPropsMixin
type jsiiProxy_CfnCisScanConfigurationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnCisScanConfigurationPropsMixin) Props() *CfnCisScanConfigurationMixinProps {
	var returns *CfnCisScanConfigurationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCisScanConfigurationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::InspectorV2::CisScanConfiguration`.
func NewCfnCisScanConfigurationPropsMixin(props *CfnCisScanConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnCisScanConfigurationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnCisScanConfigurationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCisScanConfigurationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCisScanConfigurationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::InspectorV2::CisScanConfiguration`.
func NewCfnCisScanConfigurationPropsMixin_Override(c CfnCisScanConfigurationPropsMixin, props *CfnCisScanConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCisScanConfigurationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnCisScanConfigurationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCisScanConfigurationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCisScanConfigurationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCisScanConfigurationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnCisScanConfigurationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCisScanConfigurationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnCisScanConfigurationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

