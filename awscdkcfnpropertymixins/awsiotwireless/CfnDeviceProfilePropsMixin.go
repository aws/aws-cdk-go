package awsiotwireless

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsiotwireless/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a new device profile.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnDeviceProfilePropsMixin := awscdkcfnpropertymixins.Aws_iotwireless.NewCfnDeviceProfilePropsMixin(&CfnDeviceProfileMixinProps{
//   	LoRaWan: &LoRaWANDeviceProfileProperty{
//   		ClassBTimeout: jsii.Number(123),
//   		ClassCTimeout: jsii.Number(123),
//   		FactoryPresetFreqsList: &[]interface{}{
//   			jsii.Number(123),
//   		},
//   		MacVersion: jsii.String("macVersion"),
//   		MaxDutyCycle: jsii.Number(123),
//   		MaxEirp: jsii.Number(123),
//   		PingSlotDr: jsii.Number(123),
//   		PingSlotFreq: jsii.Number(123),
//   		PingSlotPeriod: jsii.Number(123),
//   		RegParamsRevision: jsii.String("regParamsRevision"),
//   		RfRegion: jsii.String("rfRegion"),
//   		RxDataRate2: jsii.Number(123),
//   		RxDelay1: jsii.Number(123),
//   		RxDrOffset1: jsii.Number(123),
//   		RxFreq2: jsii.Number(123),
//   		Supports32BitFCnt: jsii.Boolean(false),
//   		SupportsClassB: jsii.Boolean(false),
//   		SupportsClassC: jsii.Boolean(false),
//   		SupportsJoin: jsii.Boolean(false),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iotwireless-deviceprofile.html
//
type CfnDeviceProfilePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnDeviceProfileMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnDeviceProfilePropsMixin
type jsiiProxy_CfnDeviceProfilePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnDeviceProfilePropsMixin) Props() *CfnDeviceProfileMixinProps {
	var returns *CfnDeviceProfileMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnDeviceProfilePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::IoTWireless::DeviceProfile`.
func NewCfnDeviceProfilePropsMixin(props *CfnDeviceProfileMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnDeviceProfilePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnDeviceProfilePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnDeviceProfilePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iotwireless.CfnDeviceProfilePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::IoTWireless::DeviceProfile`.
func NewCfnDeviceProfilePropsMixin_Override(c CfnDeviceProfilePropsMixin, props *CfnDeviceProfileMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iotwireless.CfnDeviceProfilePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnDeviceProfilePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnDeviceProfilePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_iotwireless.CfnDeviceProfilePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnDeviceProfilePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_iotwireless.CfnDeviceProfilePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnDeviceProfilePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnDeviceProfilePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

