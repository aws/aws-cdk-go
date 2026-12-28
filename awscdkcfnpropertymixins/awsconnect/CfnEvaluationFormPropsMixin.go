package awsconnect

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsconnect/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an evaluation form for the specified Connect Customer instance.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var evaluationFormItemEnablementConditionProperty_ EvaluationFormItemEnablementConditionProperty
//   var evaluationFormSectionProperty_ EvaluationFormSectionProperty
//   var mergeStrategy IMergeStrategy
//
//   cfnEvaluationFormPropsMixin := awscdkcfnpropertymixins.Aws_connect.NewCfnEvaluationFormPropsMixin(&CfnEvaluationFormMixinProps{
//   	AiVersion: jsii.String("aiVersion"),
//   	AutoEvaluationConfiguration: &AutoEvaluationConfigurationProperty{
//   		Enabled: jsii.Boolean(false),
//   	},
//   	Description: jsii.String("description"),
//   	InstanceArn: jsii.String("instanceArn"),
//   	Items: &[]interface{}{
//   		&EvaluationFormBaseItemProperty{
//   			Section: &EvaluationFormSectionProperty{
//   				Instructions: jsii.String("instructions"),
//   				IsExcludedFromScoring: jsii.Boolean(false),
//   				Items: &[]interface{}{
//   					&EvaluationFormItemProperty{
//   						Question: &EvaluationFormQuestionProperty{
//   							Enablement: &EvaluationFormItemEnablementConfigurationProperty{
//   								Action: jsii.String("action"),
//   								Condition: &EvaluationFormItemEnablementConditionProperty{
//   									Operands: &[]interface{}{
//   										&EvaluationFormItemEnablementConditionOperandProperty{
//   											Condition: evaluationFormItemEnablementConditionProperty_,
//   											Expression: &EvaluationFormItemEnablementExpressionProperty{
//   												Comparator: jsii.String("comparator"),
//   												Source: &EvaluationFormItemEnablementSourceProperty{
//   													AiMetricsField: jsii.String("aiMetricsField"),
//   													ContactAttributeKey: jsii.String("contactAttributeKey"),
//   													ContactField: jsii.String("contactField"),
//   													EvaluationMetadataField: jsii.String("evaluationMetadataField"),
//   													RefId: jsii.String("refId"),
//   													SegmentAttributeKey: jsii.String("segmentAttributeKey"),
//   													Type: jsii.String("type"),
//   												},
//   												Values: &[]interface{}{
//   													&EvaluationFormItemEnablementSourceValueProperty{
//   														BooleanValue: jsii.Boolean(false),
//   														NumericValue: jsii.Number(123),
//   														RefId: jsii.String("refId"),
//   														StringValue: jsii.String("stringValue"),
//   														Type: jsii.String("type"),
//   													},
//   												},
//   											},
//   										},
//   									},
//   									Operator: jsii.String("operator"),
//   								},
//   								DefaultAction: jsii.String("defaultAction"),
//   							},
//   							Instructions: jsii.String("instructions"),
//   							MetricConfiguration: &EvaluationFormMetricConfigurationProperty{
//   								MetricName: jsii.String("metricName"),
//   								MetricType: jsii.String("metricType"),
//   							},
//   							NotApplicableEnabled: jsii.Boolean(false),
//   							QuestionType: jsii.String("questionType"),
//   							QuestionTypeProperties: &EvaluationFormQuestionTypePropertiesProperty{
//   								MultiSelect: &EvaluationFormMultiSelectQuestionPropertiesProperty{
//   									Automation: &EvaluationFormMultiSelectQuestionAutomationProperty{
//   										AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   											SourceType: jsii.String("sourceType"),
//   										},
//   										DefaultOptionRefIds: &[]*string{
//   											jsii.String("defaultOptionRefIds"),
//   										},
//   										Options: &[]interface{}{
//   											&EvaluationFormMultiSelectQuestionAutomationOptionProperty{
//   												RuleCategory: &MultiSelectQuestionRuleCategoryAutomationProperty{
//   													Category: jsii.String("category"),
//   													Condition: jsii.String("condition"),
//   													OptionRefIds: &[]*string{
//   														jsii.String("optionRefIds"),
//   													},
//   												},
//   											},
//   										},
//   									},
//   									DisplayAs: jsii.String("displayAs"),
//   									Options: &[]interface{}{
//   										&EvaluationFormMultiSelectQuestionOptionProperty{
//   											AutomaticFail: jsii.Boolean(false),
//   											AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   												TargetSection: jsii.String("targetSection"),
//   											},
//   											PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   												IsBonus: jsii.Boolean(false),
//   												PointValue: jsii.Number(123),
//   											},
//   											RefId: jsii.String("refId"),
//   											Score: jsii.Number(123),
//   											Text: jsii.String("text"),
//   										},
//   									},
//   								},
//   								Numeric: &EvaluationFormNumericQuestionPropertiesProperty{
//   									Automation: &EvaluationFormNumericQuestionAutomationProperty{
//   										AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   											SourceType: jsii.String("sourceType"),
//   										},
//   										PropertyValue: &NumericQuestionPropertyValueAutomationProperty{
//   											Label: jsii.String("label"),
//   										},
//   									},
//   									MaxValue: jsii.Number(123),
//   									MinValue: jsii.Number(123),
//   									Options: &[]interface{}{
//   										&EvaluationFormNumericQuestionOptionProperty{
//   											AutomaticFail: jsii.Boolean(false),
//   											AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   												TargetSection: jsii.String("targetSection"),
//   											},
//   											MaxValue: jsii.Number(123),
//   											MinValue: jsii.Number(123),
//   											PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   												IsBonus: jsii.Boolean(false),
//   												PointValue: jsii.Number(123),
//   											},
//   											Score: jsii.Number(123),
//   										},
//   									},
//   								},
//   								SingleSelect: &EvaluationFormSingleSelectQuestionPropertiesProperty{
//   									Automation: &EvaluationFormSingleSelectQuestionAutomationProperty{
//   										AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   											SourceType: jsii.String("sourceType"),
//   										},
//   										DefaultOptionRefId: jsii.String("defaultOptionRefId"),
//   										Options: &[]interface{}{
//   											&EvaluationFormSingleSelectQuestionAutomationOptionProperty{
//   												RuleCategory: &SingleSelectQuestionRuleCategoryAutomationProperty{
//   													Category: jsii.String("category"),
//   													Condition: jsii.String("condition"),
//   													OptionRefId: jsii.String("optionRefId"),
//   												},
//   											},
//   										},
//   									},
//   									DisplayAs: jsii.String("displayAs"),
//   									Options: &[]interface{}{
//   										&EvaluationFormSingleSelectQuestionOptionProperty{
//   											AutomaticFail: jsii.Boolean(false),
//   											AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   												TargetSection: jsii.String("targetSection"),
//   											},
//   											PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   												IsBonus: jsii.Boolean(false),
//   												PointValue: jsii.Number(123),
//   											},
//   											RefId: jsii.String("refId"),
//   											Score: jsii.Number(123),
//   											Text: jsii.String("text"),
//   										},
//   									},
//   								},
//   								Text: &EvaluationFormTextQuestionPropertiesProperty{
//   									Automation: &EvaluationFormTextQuestionAutomationProperty{
//   										AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   											SourceType: jsii.String("sourceType"),
//   										},
//   									},
//   								},
//   							},
//   							RefId: jsii.String("refId"),
//   							ScoringConfiguration: &EvaluationFormQuestionScoringConfigurationProperty{
//   								IsExcludedFromScoring: jsii.Boolean(false),
//   								PointsConfiguration: &QuestionPointsConfigurationProperty{
//   									IsBonus: jsii.Boolean(false),
//   									MaxPointValue: jsii.Number(123),
//   									MinPointValue: jsii.Number(123),
//   								},
//   								ScoreThresholds: &[]interface{}{
//   									&EvaluationFormScoreThresholdProperty{
//   										MaxScorePercentage: jsii.Number(123),
//   										MinScorePercentage: jsii.Number(123),
//   										PerformanceCategory: jsii.String("performanceCategory"),
//   									},
//   								},
//   							},
//   							Title: jsii.String("title"),
//   							Weight: jsii.Number(123),
//   						},
//   						Section: evaluationFormSectionProperty_,
//   					},
//   				},
//   				RefId: jsii.String("refId"),
//   				ScoreThresholds: &[]interface{}{
//   					&EvaluationFormScoreThresholdProperty{
//   						MaxScorePercentage: jsii.Number(123),
//   						MinScorePercentage: jsii.Number(123),
//   						PerformanceCategory: jsii.String("performanceCategory"),
//   					},
//   				},
//   				Title: jsii.String("title"),
//   				Weight: jsii.Number(123),
//   			},
//   		},
//   	},
//   	LanguageConfiguration: &EvaluationFormLanguageConfigurationProperty{
//   		FormLanguage: jsii.String("formLanguage"),
//   	},
//   	ReviewConfiguration: &EvaluationReviewConfigurationProperty{
//   		EligibilityDays: jsii.Number(123),
//   		ReviewNotificationRecipients: &[]interface{}{
//   			&EvaluationReviewNotificationRecipientProperty{
//   				Type: jsii.String("type"),
//   				Value: &EvaluationReviewNotificationRecipientValueProperty{
//   					UserId: jsii.String("userId"),
//   				},
//   			},
//   		},
//   	},
//   	ScoringStrategy: &ScoringStrategyProperty{
//   		Mode: jsii.String("mode"),
//   		ScoreThresholds: &[]interface{}{
//   			&EvaluationFormScoreThresholdProperty{
//   				MaxScorePercentage: jsii.Number(123),
//   				MinScorePercentage: jsii.Number(123),
//   				PerformanceCategory: jsii.String("performanceCategory"),
//   			},
//   		},
//   		Status: jsii.String("status"),
//   	},
//   	Status: jsii.String("status"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TargetConfiguration: &EvaluationFormTargetConfigurationProperty{
//   		AutomatedParticipantRole: jsii.String("automatedParticipantRole"),
//   		ContactInteractionType: jsii.String("contactInteractionType"),
//   	},
//   	Title: jsii.String("title"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connect-evaluationform.html
//
type CfnEvaluationFormPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnEvaluationFormMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnEvaluationFormPropsMixin
type jsiiProxy_CfnEvaluationFormPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnEvaluationFormPropsMixin) Props() *CfnEvaluationFormMixinProps {
	var returns *CfnEvaluationFormMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnEvaluationFormPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Connect::EvaluationForm`.
func NewCfnEvaluationFormPropsMixin(props *CfnEvaluationFormMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnEvaluationFormPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnEvaluationFormPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnEvaluationFormPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_connect.CfnEvaluationFormPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Connect::EvaluationForm`.
func NewCfnEvaluationFormPropsMixin_Override(c CfnEvaluationFormPropsMixin, props *CfnEvaluationFormMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_connect.CfnEvaluationFormPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnEvaluationFormPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnEvaluationFormPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_connect.CfnEvaluationFormPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnEvaluationFormPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_connect.CfnEvaluationFormPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnEvaluationFormPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnEvaluationFormPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

