package awsbedrockagentcore

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsbedrockagentcore/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::BedrockAgentCore::OnlineEvaluationConfig - Creates an online evaluation configuration for continuous monitoring of agent performance.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnOnlineEvaluationConfigPropsMixin := awscdkcfnpropertymixins.Aws_bedrockagentcore.NewCfnOnlineEvaluationConfigPropsMixin(&CfnOnlineEvaluationConfigMixinProps{
//   	ClusteringConfig: &ClusteringConfigProperty{
//   		Frequencies: &[]*string{
//   			jsii.String("frequencies"),
//   		},
//   	},
//   	DataSourceConfig: &DataSourceConfigProperty{
//   		CloudWatchLogs: &CloudWatchLogsInputConfigProperty{
//   			LogGroupNamePrefixes: &[]*string{
//   				jsii.String("logGroupNamePrefixes"),
//   			},
//   			LogGroupNames: &[]*string{
//   				jsii.String("logGroupNames"),
//   			},
//   			ServiceNames: &[]*string{
//   				jsii.String("serviceNames"),
//   			},
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	EvaluationExecutionRoleArn: jsii.String("evaluationExecutionRoleArn"),
//   	Evaluators: &[]interface{}{
//   		&EvaluatorReferenceProperty{
//   			EvaluatorId: jsii.String("evaluatorId"),
//   		},
//   	},
//   	ExecutionStatus: jsii.String("executionStatus"),
//   	Insights: &[]interface{}{
//   		&InsightProperty{
//   			InsightId: jsii.String("insightId"),
//   		},
//   	},
//   	OnlineEvaluationConfigName: jsii.String("onlineEvaluationConfigName"),
//   	OutputConfig: &OutputConfigProperty{
//   		CloudWatchConfig: &CloudWatchOutputConfigProperty{
//   			LogGroupName: jsii.String("logGroupName"),
//   			MetricsNamespace: jsii.String("metricsNamespace"),
//   			ResultDestination: jsii.String("resultDestination"),
//   		},
//   	},
//   	Rule: &RuleProperty{
//   		Filters: &[]interface{}{
//   			&FilterProperty{
//   				Key: jsii.String("key"),
//   				Operator: jsii.String("operator"),
//   				Value: &FilterValueProperty{
//   					BooleanValue: jsii.Boolean(false),
//   					DoubleValue: jsii.Number(123),
//   					StringValue: jsii.String("stringValue"),
//   				},
//   			},
//   		},
//   		SamplingConfig: &SamplingConfigProperty{
//   			SamplingPercentage: jsii.Number(123),
//   		},
//   		SessionConfig: &SessionConfigProperty{
//   			SessionTimeoutMinutes: jsii.Number(123),
//   		},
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-onlineevaluationconfig.html
//
type CfnOnlineEvaluationConfigPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnOnlineEvaluationConfigMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnOnlineEvaluationConfigPropsMixin
type jsiiProxy_CfnOnlineEvaluationConfigPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnOnlineEvaluationConfigPropsMixin) Props() *CfnOnlineEvaluationConfigMixinProps {
	var returns *CfnOnlineEvaluationConfigMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnOnlineEvaluationConfigPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::BedrockAgentCore::OnlineEvaluationConfig`.
func NewCfnOnlineEvaluationConfigPropsMixin(props *CfnOnlineEvaluationConfigMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnOnlineEvaluationConfigPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnOnlineEvaluationConfigPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnOnlineEvaluationConfigPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnOnlineEvaluationConfigPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::BedrockAgentCore::OnlineEvaluationConfig`.
func NewCfnOnlineEvaluationConfigPropsMixin_Override(c CfnOnlineEvaluationConfigPropsMixin, props *CfnOnlineEvaluationConfigMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnOnlineEvaluationConfigPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnOnlineEvaluationConfigPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnOnlineEvaluationConfigPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnOnlineEvaluationConfigPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnOnlineEvaluationConfigPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnOnlineEvaluationConfigPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnOnlineEvaluationConfigPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnOnlineEvaluationConfigPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

