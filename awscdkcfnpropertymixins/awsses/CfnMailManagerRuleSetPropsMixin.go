package awsses

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsses/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource to create a rule set for a Mail Manager ingress endpoint which contains a list of rules that are evaluated sequentially for each email.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var drop interface{}
//   var mergeStrategy IMergeStrategy
//
//   cfnMailManagerRuleSetPropsMixin := awscdkcfnpropertymixins.Aws_ses.NewCfnMailManagerRuleSetPropsMixin(&CfnMailManagerRuleSetMixinProps{
//   	Rules: &[]interface{}{
//   		&RuleProperty{
//   			Actions: &[]interface{}{
//   				&RuleActionProperty{
//   					AddHeader: &AddHeaderActionProperty{
//   						HeaderName: jsii.String("headerName"),
//   						HeaderValue: jsii.String("headerValue"),
//   					},
//   					Archive: &ArchiveActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						TargetArchive: jsii.String("targetArchive"),
//   					},
//   					Bounce: &BounceActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						DiagnosticMessage: jsii.String("diagnosticMessage"),
//   						Message: jsii.String("message"),
//   						RoleArn: jsii.String("roleArn"),
//   						Sender: jsii.String("sender"),
//   						SmtpReplyCode: jsii.String("smtpReplyCode"),
//   						StatusCode: jsii.String("statusCode"),
//   					},
//   					DeliverToMailbox: &DeliverToMailboxActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						MailboxArn: jsii.String("mailboxArn"),
//   						RoleArn: jsii.String("roleArn"),
//   					},
//   					DeliverToQBusiness: &DeliverToQBusinessActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						ApplicationId: jsii.String("applicationId"),
//   						IndexId: jsii.String("indexId"),
//   						RoleArn: jsii.String("roleArn"),
//   					},
//   					Drop: drop,
//   					InvokeLambda: &InvokeLambdaActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						FunctionArn: jsii.String("functionArn"),
//   						InvocationType: jsii.String("invocationType"),
//   						RetryTimeMinutes: jsii.Number(123),
//   						RoleArn: jsii.String("roleArn"),
//   					},
//   					PublishToSns: &SnsActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						Encoding: jsii.String("encoding"),
//   						PayloadType: jsii.String("payloadType"),
//   						RoleArn: jsii.String("roleArn"),
//   						TopicArn: jsii.String("topicArn"),
//   					},
//   					Relay: &RelayActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						MailFrom: jsii.String("mailFrom"),
//   						Relay: jsii.String("relay"),
//   					},
//   					ReplaceRecipient: &ReplaceRecipientActionProperty{
//   						ReplaceWith: &[]*string{
//   							jsii.String("replaceWith"),
//   						},
//   					},
//   					Reply: &ReplyActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						ConfigurationSetName: jsii.String("configurationSetName"),
//   						Engine: &ReplyEngineProperty{
//   							AgentCoreHarness: &AgentCoreHarnessReplyEngineProperty{
//   								AgentHarnessArn: jsii.String("agentHarnessArn"),
//   								HarnessQualifier: jsii.String("harnessQualifier"),
//   							},
//   							AgentCoreRuntime: &AgentCoreRuntimeReplyEngineProperty{
//   								AgentRuntimeArn: jsii.String("agentRuntimeArn"),
//   								RuntimeQualifier: jsii.String("runtimeQualifier"),
//   							},
//   							Lambda: &LambdaReplyEngineProperty{
//   								FunctionArn: jsii.String("functionArn"),
//   							},
//   						},
//   						FromEmailAddress: jsii.String("fromEmailAddress"),
//   						RetryTimeMinutes: jsii.Number(123),
//   						RoleArn: jsii.String("roleArn"),
//   					},
//   					Send: &SendActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						RoleArn: jsii.String("roleArn"),
//   					},
//   					WriteToS3: &S3ActionProperty{
//   						ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   						RoleArn: jsii.String("roleArn"),
//   						S3Bucket: jsii.String("s3Bucket"),
//   						S3Prefix: jsii.String("s3Prefix"),
//   						S3SseKmsKeyId: jsii.String("s3SseKmsKeyId"),
//   					},
//   				},
//   			},
//   			Conditions: &[]interface{}{
//   				&RuleConditionProperty{
//   					BooleanExpression: &RuleBooleanExpressionProperty{
//   						Evaluate: &RuleBooleanToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   							IsInAddressList: &RuleIsInAddressListProperty{
//   								AddressLists: &[]*string{
//   									jsii.String("addressLists"),
//   								},
//   								Attribute: jsii.String("attribute"),
//   							},
//   						},
//   						Operator: jsii.String("operator"),
//   					},
//   					DmarcExpression: &RuleDmarcExpressionProperty{
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					IpExpression: &RuleIpExpressionProperty{
//   						Evaluate: &RuleIpToEvaluateProperty{
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					NumberExpression: &RuleNumberExpressionProperty{
//   						Evaluate: &RuleNumberToEvaluateProperty{
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Value: jsii.Number(123),
//   					},
//   					StringExpression: &RuleStringExpressionProperty{
//   						Evaluate: &RuleStringToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   							ClientCertificateAttribute: jsii.String("clientCertificateAttribute"),
//   							MimeHeaderAttribute: jsii.String("mimeHeaderAttribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					VerdictExpression: &RuleVerdictExpressionProperty{
//   						Evaluate: &RuleVerdictToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   				},
//   			},
//   			Name: jsii.String("name"),
//   			Unless: &[]interface{}{
//   				&RuleConditionProperty{
//   					BooleanExpression: &RuleBooleanExpressionProperty{
//   						Evaluate: &RuleBooleanToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   							IsInAddressList: &RuleIsInAddressListProperty{
//   								AddressLists: &[]*string{
//   									jsii.String("addressLists"),
//   								},
//   								Attribute: jsii.String("attribute"),
//   							},
//   						},
//   						Operator: jsii.String("operator"),
//   					},
//   					DmarcExpression: &RuleDmarcExpressionProperty{
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					IpExpression: &RuleIpExpressionProperty{
//   						Evaluate: &RuleIpToEvaluateProperty{
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					NumberExpression: &RuleNumberExpressionProperty{
//   						Evaluate: &RuleNumberToEvaluateProperty{
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Value: jsii.Number(123),
//   					},
//   					StringExpression: &RuleStringExpressionProperty{
//   						Evaluate: &RuleStringToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   							ClientCertificateAttribute: jsii.String("clientCertificateAttribute"),
//   							MimeHeaderAttribute: jsii.String("mimeHeaderAttribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   					VerdictExpression: &RuleVerdictExpressionProperty{
//   						Evaluate: &RuleVerdictToEvaluateProperty{
//   							Analysis: &AnalysisProperty{
//   								Analyzer: jsii.String("analyzer"),
//   								ResultField: jsii.String("resultField"),
//   							},
//   							Attribute: jsii.String("attribute"),
//   						},
//   						Operator: jsii.String("operator"),
//   						Values: &[]*string{
//   							jsii.String("values"),
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-mailmanagerruleset.html
//
type CfnMailManagerRuleSetPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnMailManagerRuleSetMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnMailManagerRuleSetPropsMixin
type jsiiProxy_CfnMailManagerRuleSetPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnMailManagerRuleSetPropsMixin) Props() *CfnMailManagerRuleSetMixinProps {
	var returns *CfnMailManagerRuleSetMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMailManagerRuleSetPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SES::MailManagerRuleSet`.
func NewCfnMailManagerRuleSetPropsMixin(props *CfnMailManagerRuleSetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnMailManagerRuleSetPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnMailManagerRuleSetPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnMailManagerRuleSetPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerRuleSetPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SES::MailManagerRuleSet`.
func NewCfnMailManagerRuleSetPropsMixin_Override(c CfnMailManagerRuleSetPropsMixin, props *CfnMailManagerRuleSetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerRuleSetPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnMailManagerRuleSetPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMailManagerRuleSetPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerRuleSetPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnMailManagerRuleSetPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnMailManagerRuleSetPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnMailManagerRuleSetPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnMailManagerRuleSetPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

