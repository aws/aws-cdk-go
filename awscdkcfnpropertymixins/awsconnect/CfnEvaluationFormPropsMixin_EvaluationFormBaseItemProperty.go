package awsconnect


// An item at the root level.
//
// All items must be sections.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var evaluationFormItemEnablementConditionProperty_ EvaluationFormItemEnablementConditionProperty
//   var evaluationFormSectionProperty_ EvaluationFormSectionProperty
//
//   evaluationFormBaseItemProperty := &EvaluationFormBaseItemProperty{
//   	Section: &EvaluationFormSectionProperty{
//   		Instructions: jsii.String("instructions"),
//   		IsExcludedFromScoring: jsii.Boolean(false),
//   		Items: &[]interface{}{
//   			&EvaluationFormItemProperty{
//   				Question: &EvaluationFormQuestionProperty{
//   					Enablement: &EvaluationFormItemEnablementConfigurationProperty{
//   						Action: jsii.String("action"),
//   						Condition: &EvaluationFormItemEnablementConditionProperty{
//   							Operands: &[]interface{}{
//   								&EvaluationFormItemEnablementConditionOperandProperty{
//   									Condition: evaluationFormItemEnablementConditionProperty_,
//   									Expression: &EvaluationFormItemEnablementExpressionProperty{
//   										Comparator: jsii.String("comparator"),
//   										Source: &EvaluationFormItemEnablementSourceProperty{
//   											AiMetricsField: jsii.String("aiMetricsField"),
//   											ContactAttributeKey: jsii.String("contactAttributeKey"),
//   											ContactField: jsii.String("contactField"),
//   											EvaluationMetadataField: jsii.String("evaluationMetadataField"),
//   											RefId: jsii.String("refId"),
//   											SegmentAttributeKey: jsii.String("segmentAttributeKey"),
//   											Type: jsii.String("type"),
//   										},
//   										Values: &[]interface{}{
//   											&EvaluationFormItemEnablementSourceValueProperty{
//   												BooleanValue: jsii.Boolean(false),
//   												NumericValue: jsii.Number(123),
//   												RefId: jsii.String("refId"),
//   												StringValue: jsii.String("stringValue"),
//   												Type: jsii.String("type"),
//   											},
//   										},
//   									},
//   								},
//   							},
//   							Operator: jsii.String("operator"),
//   						},
//   						DefaultAction: jsii.String("defaultAction"),
//   					},
//   					Instructions: jsii.String("instructions"),
//   					MetricConfiguration: &EvaluationFormMetricConfigurationProperty{
//   						MetricName: jsii.String("metricName"),
//   						MetricType: jsii.String("metricType"),
//   					},
//   					NotApplicableEnabled: jsii.Boolean(false),
//   					QuestionType: jsii.String("questionType"),
//   					QuestionTypeProperties: &EvaluationFormQuestionTypePropertiesProperty{
//   						MultiSelect: &EvaluationFormMultiSelectQuestionPropertiesProperty{
//   							Automation: &EvaluationFormMultiSelectQuestionAutomationProperty{
//   								AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   									SourceType: jsii.String("sourceType"),
//   								},
//   								DefaultOptionRefIds: &[]*string{
//   									jsii.String("defaultOptionRefIds"),
//   								},
//   								Options: &[]interface{}{
//   									&EvaluationFormMultiSelectQuestionAutomationOptionProperty{
//   										RuleCategory: &MultiSelectQuestionRuleCategoryAutomationProperty{
//   											Category: jsii.String("category"),
//   											Condition: jsii.String("condition"),
//   											OptionRefIds: &[]*string{
//   												jsii.String("optionRefIds"),
//   											},
//   										},
//   									},
//   								},
//   							},
//   							DisplayAs: jsii.String("displayAs"),
//   							Options: &[]interface{}{
//   								&EvaluationFormMultiSelectQuestionOptionProperty{
//   									AutomaticFail: jsii.Boolean(false),
//   									AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   										TargetSection: jsii.String("targetSection"),
//   									},
//   									PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   										IsBonus: jsii.Boolean(false),
//   										PointValue: jsii.Number(123),
//   									},
//   									RefId: jsii.String("refId"),
//   									Score: jsii.Number(123),
//   									Text: jsii.String("text"),
//   								},
//   							},
//   						},
//   						Numeric: &EvaluationFormNumericQuestionPropertiesProperty{
//   							Automation: &EvaluationFormNumericQuestionAutomationProperty{
//   								AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   									SourceType: jsii.String("sourceType"),
//   								},
//   								PropertyValue: &NumericQuestionPropertyValueAutomationProperty{
//   									Label: jsii.String("label"),
//   								},
//   							},
//   							MaxValue: jsii.Number(123),
//   							MinValue: jsii.Number(123),
//   							Options: &[]interface{}{
//   								&EvaluationFormNumericQuestionOptionProperty{
//   									AutomaticFail: jsii.Boolean(false),
//   									AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   										TargetSection: jsii.String("targetSection"),
//   									},
//   									MaxValue: jsii.Number(123),
//   									MinValue: jsii.Number(123),
//   									PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   										IsBonus: jsii.Boolean(false),
//   										PointValue: jsii.Number(123),
//   									},
//   									Score: jsii.Number(123),
//   								},
//   							},
//   						},
//   						SingleSelect: &EvaluationFormSingleSelectQuestionPropertiesProperty{
//   							Automation: &EvaluationFormSingleSelectQuestionAutomationProperty{
//   								AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   									SourceType: jsii.String("sourceType"),
//   								},
//   								DefaultOptionRefId: jsii.String("defaultOptionRefId"),
//   								Options: &[]interface{}{
//   									&EvaluationFormSingleSelectQuestionAutomationOptionProperty{
//   										RuleCategory: &SingleSelectQuestionRuleCategoryAutomationProperty{
//   											Category: jsii.String("category"),
//   											Condition: jsii.String("condition"),
//   											OptionRefId: jsii.String("optionRefId"),
//   										},
//   									},
//   								},
//   							},
//   							DisplayAs: jsii.String("displayAs"),
//   							Options: &[]interface{}{
//   								&EvaluationFormSingleSelectQuestionOptionProperty{
//   									AutomaticFail: jsii.Boolean(false),
//   									AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   										TargetSection: jsii.String("targetSection"),
//   									},
//   									PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   										IsBonus: jsii.Boolean(false),
//   										PointValue: jsii.Number(123),
//   									},
//   									RefId: jsii.String("refId"),
//   									Score: jsii.Number(123),
//   									Text: jsii.String("text"),
//   								},
//   							},
//   						},
//   						Text: &EvaluationFormTextQuestionPropertiesProperty{
//   							Automation: &EvaluationFormTextQuestionAutomationProperty{
//   								AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   									SourceType: jsii.String("sourceType"),
//   								},
//   							},
//   						},
//   					},
//   					RefId: jsii.String("refId"),
//   					ScoringConfiguration: &EvaluationFormQuestionScoringConfigurationProperty{
//   						IsExcludedFromScoring: jsii.Boolean(false),
//   						PointsConfiguration: &QuestionPointsConfigurationProperty{
//   							IsBonus: jsii.Boolean(false),
//   							MaxPointValue: jsii.Number(123),
//   							MinPointValue: jsii.Number(123),
//   						},
//   						ScoreThresholds: &[]interface{}{
//   							&EvaluationFormScoreThresholdProperty{
//   								MaxScorePercentage: jsii.Number(123),
//   								MinScorePercentage: jsii.Number(123),
//   								PerformanceCategory: jsii.String("performanceCategory"),
//   							},
//   						},
//   					},
//   					Title: jsii.String("title"),
//   					Weight: jsii.Number(123),
//   				},
//   				Section: evaluationFormSectionProperty_,
//   			},
//   		},
//   		RefId: jsii.String("refId"),
//   		ScoreThresholds: &[]interface{}{
//   			&EvaluationFormScoreThresholdProperty{
//   				MaxScorePercentage: jsii.Number(123),
//   				MinScorePercentage: jsii.Number(123),
//   				PerformanceCategory: jsii.String("performanceCategory"),
//   			},
//   		},
//   		Title: jsii.String("title"),
//   		Weight: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformbaseitem.html
//
type CfnEvaluationFormPropsMixin_EvaluationFormBaseItemProperty struct {
	// A subsection or inner section of an item.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformbaseitem.html#cfn-connect-evaluationform-evaluationformbaseitem-section
	//
	Section interface{} `field:"optional" json:"section" yaml:"section"`
}

