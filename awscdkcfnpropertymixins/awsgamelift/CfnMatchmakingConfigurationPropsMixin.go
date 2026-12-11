package awsgamelift

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsgamelift/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::GameLift::MatchmakingConfiguration` resource defines a new matchmaking configuration for use with FlexMatch.
//
// Whether you're using FlexMatch with GameLift hosting or as a standalone matchmaking service, the matchmaking configuration sets out rules for matching players and forming teams. If you're using GameLift hosting, it also defines how to start game sessions for each match. Your matchmaking system can use multiple configurations to handle different game scenarios. All matchmaking requests identify the matchmaking configuration to use and provide player attributes that are consistent with that configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnMatchmakingConfigurationPropsMixin := awscdkcfnpropertymixins.Aws_gamelift.NewCfnMatchmakingConfigurationPropsMixin(&CfnMatchmakingConfigurationMixinProps{
//   	AcceptanceRequired: jsii.Boolean(false),
//   	AcceptanceTimeoutSeconds: jsii.Number(123),
//   	AdditionalPlayerCount: jsii.Number(123),
//   	BackfillMode: jsii.String("backfillMode"),
//   	CreationTime: jsii.String("creationTime"),
//   	CustomEventData: jsii.String("customEventData"),
//   	Description: jsii.String("description"),
//   	FlexMatchMode: jsii.String("flexMatchMode"),
//   	GameProperties: &[]interface{}{
//   		&GamePropertyProperty{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	GameSessionData: jsii.String("gameSessionData"),
//   	GameSessionQueueArns: &[]*string{
//   		jsii.String("gameSessionQueueArns"),
//   	},
//   	Name: jsii.String("name"),
//   	NotificationTarget: jsii.String("notificationTarget"),
//   	RequestTimeoutSeconds: jsii.Number(123),
//   	RuleSetArn: jsii.String("ruleSetArn"),
//   	RuleSetName: jsii.String("ruleSetName"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-gamelift-matchmakingconfiguration.html
//
type CfnMatchmakingConfigurationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnMatchmakingConfigurationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnMatchmakingConfigurationPropsMixin
type jsiiProxy_CfnMatchmakingConfigurationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnMatchmakingConfigurationPropsMixin) Props() *CfnMatchmakingConfigurationMixinProps {
	var returns *CfnMatchmakingConfigurationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMatchmakingConfigurationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::GameLift::MatchmakingConfiguration`.
func NewCfnMatchmakingConfigurationPropsMixin(props *CfnMatchmakingConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnMatchmakingConfigurationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnMatchmakingConfigurationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnMatchmakingConfigurationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_gamelift.CfnMatchmakingConfigurationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::GameLift::MatchmakingConfiguration`.
func NewCfnMatchmakingConfigurationPropsMixin_Override(c CfnMatchmakingConfigurationPropsMixin, props *CfnMatchmakingConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_gamelift.CfnMatchmakingConfigurationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnMatchmakingConfigurationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMatchmakingConfigurationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_gamelift.CfnMatchmakingConfigurationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnMatchmakingConfigurationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_gamelift.CfnMatchmakingConfigurationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnMatchmakingConfigurationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnMatchmakingConfigurationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

