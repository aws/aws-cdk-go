package awsconnect


// An item at the root level.
//
// All items must be sections.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var evaluationFormItemEnablementConditionProperty_ EvaluationFormItemEnablementConditionProperty
//   var evaluationFormSectionProperty_ EvaluationFormSectionProperty
//
//   evaluationFormBaseItemProperty := &EvaluationFormBaseItemProperty{
//   	Section: &EvaluationFormSectionProperty{
//   		RefId: jsii.String("refId"),
//   		Title: jsii.String("title"),
//
//   		// the properties below are optional
//   		Instructions: jsii.String("instructions"),
//   		IsExcludedFromScoring: jsii.Boolean(false),
//   		Items: &[]interface{}{
//   			&EvaluationFormItemProperty{
//   				Question: &EvaluationFormQuestionProperty{
//   					QuestionType: jsii.String("questionType"),
//   					RefId: jsii.String("refId"),
//   					Title: jsii.String("title"),
//
//   					// the properties below are optional
//   					Enablement: &EvaluationFormItemEnablementConfigurationProperty{
//   						Action: jsii.String("action"),
//   						Condition: &EvaluationFormItemEnablementConditionProperty{
//   							Operands: &[]interface{}{
//   								&EvaluationFormItemEnablementConditionOperandProperty{
//   									Condition: evaluationFormItemEnablementConditionProperty_,
//   									Expression: &EvaluationFormItemEnablementExpressionProperty{
//   										Comparator: jsii.String("comparator"),
//   										Source: &EvaluationFormItemEnablementSourceProperty{
//   											Type: jsii.String("type"),
//
//   											// the properties below are optional
//   											AiMetricsField: jsii.String("aiMetricsField"),
//   											ContactAttributeKey: jsii.String("contactAttributeKey"),
//   											ContactField: jsii.String("contactField"),
//   											EvaluationMetadataField: jsii.String("evaluationMetadataField"),
//   											RefId: jsii.String("refId"),
//   											SegmentAttributeKey: jsii.String("segmentAttributeKey"),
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
//
//   							// the properties below are optional
//   							Operator: jsii.String("operator"),
//   						},
//
//   						// the properties below are optional
//   						DefaultAction: jsii.String("defaultAction"),
//   					},
//   					Instructions: jsii.String("instructions"),
//   					MetricConfiguration: &EvaluationFormMetricConfigurationProperty{
//   						MetricName: jsii.String("metricName"),
//   						MetricType: jsii.String("metricType"),
//   					},
//   					NotApplicableEnabled: jsii.Boolean(false),
//   					QuestionTypeProperties: &EvaluationFormQuestionTypePropertiesProperty{
//   						MultiSelect: &EvaluationFormMultiSelectQuestionPropertiesProperty{
//   							Options: &[]interface{}{
//   								&EvaluationFormMultiSelectQuestionOptionProperty{
//   									RefId: jsii.String("refId"),
//   									Text: jsii.String("text"),
//
//   									// the properties below are optional
//   									AutomaticFail: jsii.Boolean(false),
//   									AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   										TargetSection: jsii.String("targetSection"),
//   									},
//   									PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   										PointValue: jsii.Number(123),
//
//   										// the properties below are optional
//   										IsBonus: jsii.Boolean(false),
//   									},
//   									Score: jsii.Number(123),
//   								},
//   							},
//
//   							// the properties below are optional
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
//   						},
//   						Numeric: &EvaluationFormNumericQuestionPropertiesProperty{
//   							MaxValue: jsii.Number(123),
//   							MinValue: jsii.Number(123),
//
//   							// the properties below are optional
//   							Automation: &EvaluationFormNumericQuestionAutomationProperty{
//   								AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   									SourceType: jsii.String("sourceType"),
//   								},
//   								PropertyValue: &NumericQuestionPropertyValueAutomationProperty{
//   									Label: jsii.String("label"),
//   								},
//   							},
//   							Options: &[]interface{}{
//   								&EvaluationFormNumericQuestionOptionProperty{
//   									MaxValue: jsii.Number(123),
//   									MinValue: jsii.Number(123),
//
//   									// the properties below are optional
//   									AutomaticFail: jsii.Boolean(false),
//   									AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   										TargetSection: jsii.String("targetSection"),
//   									},
//   									PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   										PointValue: jsii.Number(123),
//
//   										// the properties below are optional
//   										IsBonus: jsii.Boolean(false),
//   									},
//   									Score: jsii.Number(123),
//   								},
//   							},
//   						},
//   						SingleSelect: &EvaluationFormSingleSelectQuestionPropertiesProperty{
//   							Options: &[]interface{}{
//   								&EvaluationFormSingleSelectQuestionOptionProperty{
//   									RefId: jsii.String("refId"),
//   									Text: jsii.String("text"),
//
//   									// the properties below are optional
//   									AutomaticFail: jsii.Boolean(false),
//   									AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   										TargetSection: jsii.String("targetSection"),
//   									},
//   									PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   										PointValue: jsii.Number(123),
//
//   										// the properties below are optional
//   										IsBonus: jsii.Boolean(false),
//   									},
//   									Score: jsii.Number(123),
//   								},
//   							},
//
//   							// the properties below are optional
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
//   						},
//   						Text: &EvaluationFormTextQuestionPropertiesProperty{
//   							Automation: &EvaluationFormTextQuestionAutomationProperty{
//   								AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   									SourceType: jsii.String("sourceType"),
//   								},
//   							},
//   						},
//   					},
//   					ScoringConfiguration: &EvaluationFormQuestionScoringConfigurationProperty{
//   						IsExcludedFromScoring: jsii.Boolean(false),
//   						PointsConfiguration: &QuestionPointsConfigurationProperty{
//   							IsBonus: jsii.Boolean(false),
//   							MaxPointValue: jsii.Number(123),
//   							MinPointValue: jsii.Number(123),
//   						},
//   						ScoreThresholds: &[]interface{}{
//   							&EvaluationFormScoreThresholdProperty{
//   								PerformanceCategory: jsii.String("performanceCategory"),
//
//   								// the properties below are optional
//   								MaxScorePercentage: jsii.Number(123),
//   								MinScorePercentage: jsii.Number(123),
//   							},
//   						},
//   					},
//   					Weight: jsii.Number(123),
//   				},
//   				Section: evaluationFormSectionProperty_,
//   			},
//   		},
//   		ScoreThresholds: &[]interface{}{
//   			&EvaluationFormScoreThresholdProperty{
//   				PerformanceCategory: jsii.String("performanceCategory"),
//
//   				// the properties below are optional
//   				MaxScorePercentage: jsii.Number(123),
//   				MinScorePercentage: jsii.Number(123),
//   			},
//   		},
//   		Weight: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformbaseitem.html
//
type CfnEvaluationForm_EvaluationFormBaseItemProperty struct {
	// A subsection or inner section of an item.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformbaseitem.html#cfn-connect-evaluationform-evaluationformbaseitem-section
	//
	Section interface{} `field:"required" json:"section" yaml:"section"`
}

