package awschatbot

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awschatbot/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// > AWS Chatbot is now Amazon Q Developer . [Learn more](https://docs.aws.amazon.com//chatbot/latest/adminguide/service-rename.html) >  > `Type` attribute values remain unchanged.
//
// The `AWS::Chatbot::MicrosoftTeamsChannelConfiguration` resource configures a Microsoft Teams channel to allow users to use Amazon Q Developer with CloudFormation templates.
//
// This resource requires some setup to be done in the Amazon Q Developer in chat applications console. To provide the required Microsoft Teams team and tenant IDs, you must perform the initial authorization flow with Microsoft Teams in the Amazon Q Developer in chat applications console, then copy and paste the IDs from the console. For more details, see steps 1-3 in [Get started with Microsoft Teams](https://docs.aws.amazon.com/chatbot/latest/adminguide/teams-setup.html#teams-client-setup) in the *Amazon Q Developer in chat applications Administrator Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnMicrosoftTeamsChannelConfigurationPropsMixin := awscdkcfnpropertymixins.Aws_chatbot.NewCfnMicrosoftTeamsChannelConfigurationPropsMixin(&CfnMicrosoftTeamsChannelConfigurationMixinProps{
//   	ConfigurationName: jsii.String("configurationName"),
//   	CustomizationResourceArns: &[]*string{
//   		jsii.String("customizationResourceArns"),
//   	},
//   	GuardrailPolicies: &[]*string{
//   		jsii.String("guardrailPolicies"),
//   	},
//   	IamRoleArn: jsii.String("iamRoleArn"),
//   	LoggingLevel: jsii.String("loggingLevel"),
//   	SnsTopicArns: &[]*string{
//   		jsii.String("snsTopicArns"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TeamId: jsii.String("teamId"),
//   	TeamsChannelId: jsii.String("teamsChannelId"),
//   	TeamsChannelName: jsii.String("teamsChannelName"),
//   	TeamsTenantId: jsii.String("teamsTenantId"),
//   	UserRoleRequired: jsii.Boolean(false),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-chatbot-microsoftteamschannelconfiguration.html
//
type CfnMicrosoftTeamsChannelConfigurationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnMicrosoftTeamsChannelConfigurationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnMicrosoftTeamsChannelConfigurationPropsMixin
type jsiiProxy_CfnMicrosoftTeamsChannelConfigurationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnMicrosoftTeamsChannelConfigurationPropsMixin) Props() *CfnMicrosoftTeamsChannelConfigurationMixinProps {
	var returns *CfnMicrosoftTeamsChannelConfigurationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMicrosoftTeamsChannelConfigurationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Chatbot::MicrosoftTeamsChannelConfiguration`.
func NewCfnMicrosoftTeamsChannelConfigurationPropsMixin(props *CfnMicrosoftTeamsChannelConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnMicrosoftTeamsChannelConfigurationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnMicrosoftTeamsChannelConfigurationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnMicrosoftTeamsChannelConfigurationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_chatbot.CfnMicrosoftTeamsChannelConfigurationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Chatbot::MicrosoftTeamsChannelConfiguration`.
func NewCfnMicrosoftTeamsChannelConfigurationPropsMixin_Override(c CfnMicrosoftTeamsChannelConfigurationPropsMixin, props *CfnMicrosoftTeamsChannelConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_chatbot.CfnMicrosoftTeamsChannelConfigurationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnMicrosoftTeamsChannelConfigurationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMicrosoftTeamsChannelConfigurationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_chatbot.CfnMicrosoftTeamsChannelConfigurationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnMicrosoftTeamsChannelConfigurationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_chatbot.CfnMicrosoftTeamsChannelConfigurationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnMicrosoftTeamsChannelConfigurationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnMicrosoftTeamsChannelConfigurationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

