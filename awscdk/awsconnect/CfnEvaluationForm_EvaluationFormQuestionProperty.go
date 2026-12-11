package awsconnect


// Information about a question from an evaluation form.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var evaluationFormItemEnablementConditionProperty_ EvaluationFormItemEnablementConditionProperty
//
//   evaluationFormQuestionProperty := &EvaluationFormQuestionProperty{
//   	QuestionType: jsii.String("questionType"),
//   	RefId: jsii.String("refId"),
//   	Title: jsii.String("title"),
//
//   	// the properties below are optional
//   	Enablement: &EvaluationFormItemEnablementConfigurationProperty{
//   		Action: jsii.String("action"),
//   		Condition: &EvaluationFormItemEnablementConditionProperty{
//   			Operands: &[]interface{}{
//   				&EvaluationFormItemEnablementConditionOperandProperty{
//   					Condition: evaluationFormItemEnablementConditionProperty_,
//   					Expression: &EvaluationFormItemEnablementExpressionProperty{
//   						Comparator: jsii.String("comparator"),
//   						Source: &EvaluationFormItemEnablementSourceProperty{
//   							Type: jsii.String("type"),
//
//   							// the properties below are optional
//   							AiMetricsField: jsii.String("aiMetricsField"),
//   							ContactAttributeKey: jsii.String("contactAttributeKey"),
//   							ContactField: jsii.String("contactField"),
//   							EvaluationMetadataField: jsii.String("evaluationMetadataField"),
//   							RefId: jsii.String("refId"),
//   							SegmentAttributeKey: jsii.String("segmentAttributeKey"),
//   						},
//   						Values: &[]interface{}{
//   							&EvaluationFormItemEnablementSourceValueProperty{
//   								BooleanValue: jsii.Boolean(false),
//   								NumericValue: jsii.Number(123),
//   								RefId: jsii.String("refId"),
//   								StringValue: jsii.String("stringValue"),
//   								Type: jsii.String("type"),
//   							},
//   						},
//   					},
//   				},
//   			},
//
//   			// the properties below are optional
//   			Operator: jsii.String("operator"),
//   		},
//
//   		// the properties below are optional
//   		DefaultAction: jsii.String("defaultAction"),
//   	},
//   	Instructions: jsii.String("instructions"),
//   	MetricConfiguration: &EvaluationFormMetricConfigurationProperty{
//   		MetricName: jsii.String("metricName"),
//   		MetricType: jsii.String("metricType"),
//   	},
//   	NotApplicableEnabled: jsii.Boolean(false),
//   	QuestionTypeProperties: &EvaluationFormQuestionTypePropertiesProperty{
//   		MultiSelect: &EvaluationFormMultiSelectQuestionPropertiesProperty{
//   			Options: &[]interface{}{
//   				&EvaluationFormMultiSelectQuestionOptionProperty{
//   					RefId: jsii.String("refId"),
//   					Text: jsii.String("text"),
//
//   					// the properties below are optional
//   					AutomaticFail: jsii.Boolean(false),
//   					AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   						TargetSection: jsii.String("targetSection"),
//   					},
//   					PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   						PointValue: jsii.Number(123),
//
//   						// the properties below are optional
//   						IsBonus: jsii.Boolean(false),
//   					},
//   					Score: jsii.Number(123),
//   				},
//   			},
//
//   			// the properties below are optional
//   			Automation: &EvaluationFormMultiSelectQuestionAutomationProperty{
//   				AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   					SourceType: jsii.String("sourceType"),
//   				},
//   				DefaultOptionRefIds: &[]*string{
//   					jsii.String("defaultOptionRefIds"),
//   				},
//   				Options: &[]interface{}{
//   					&EvaluationFormMultiSelectQuestionAutomationOptionProperty{
//   						RuleCategory: &MultiSelectQuestionRuleCategoryAutomationProperty{
//   							Category: jsii.String("category"),
//   							Condition: jsii.String("condition"),
//   							OptionRefIds: &[]*string{
//   								jsii.String("optionRefIds"),
//   							},
//   						},
//   					},
//   				},
//   			},
//   			DisplayAs: jsii.String("displayAs"),
//   		},
//   		Numeric: &EvaluationFormNumericQuestionPropertiesProperty{
//   			MaxValue: jsii.Number(123),
//   			MinValue: jsii.Number(123),
//
//   			// the properties below are optional
//   			Automation: &EvaluationFormNumericQuestionAutomationProperty{
//   				AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   					SourceType: jsii.String("sourceType"),
//   				},
//   				PropertyValue: &NumericQuestionPropertyValueAutomationProperty{
//   					Label: jsii.String("label"),
//   				},
//   			},
//   			Options: &[]interface{}{
//   				&EvaluationFormNumericQuestionOptionProperty{
//   					MaxValue: jsii.Number(123),
//   					MinValue: jsii.Number(123),
//
//   					// the properties below are optional
//   					AutomaticFail: jsii.Boolean(false),
//   					AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   						TargetSection: jsii.String("targetSection"),
//   					},
//   					PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   						PointValue: jsii.Number(123),
//
//   						// the properties below are optional
//   						IsBonus: jsii.Boolean(false),
//   					},
//   					Score: jsii.Number(123),
//   				},
//   			},
//   		},
//   		SingleSelect: &EvaluationFormSingleSelectQuestionPropertiesProperty{
//   			Options: &[]interface{}{
//   				&EvaluationFormSingleSelectQuestionOptionProperty{
//   					RefId: jsii.String("refId"),
//   					Text: jsii.String("text"),
//
//   					// the properties below are optional
//   					AutomaticFail: jsii.Boolean(false),
//   					AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   						TargetSection: jsii.String("targetSection"),
//   					},
//   					PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   						PointValue: jsii.Number(123),
//
//   						// the properties below are optional
//   						IsBonus: jsii.Boolean(false),
//   					},
//   					Score: jsii.Number(123),
//   				},
//   			},
//
//   			// the properties below are optional
//   			Automation: &EvaluationFormSingleSelectQuestionAutomationProperty{
//   				AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   					SourceType: jsii.String("sourceType"),
//   				},
//   				DefaultOptionRefId: jsii.String("defaultOptionRefId"),
//   				Options: &[]interface{}{
//   					&EvaluationFormSingleSelectQuestionAutomationOptionProperty{
//   						RuleCategory: &SingleSelectQuestionRuleCategoryAutomationProperty{
//   							Category: jsii.String("category"),
//   							Condition: jsii.String("condition"),
//   							OptionRefId: jsii.String("optionRefId"),
//   						},
//   					},
//   				},
//   			},
//   			DisplayAs: jsii.String("displayAs"),
//   		},
//   		Text: &EvaluationFormTextQuestionPropertiesProperty{
//   			Automation: &EvaluationFormTextQuestionAutomationProperty{
//   				AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   					SourceType: jsii.String("sourceType"),
//   				},
//   			},
//   		},
//   	},
//   	ScoringConfiguration: &EvaluationFormQuestionScoringConfigurationProperty{
//   		IsExcludedFromScoring: jsii.Boolean(false),
//   		PointsConfiguration: &QuestionPointsConfigurationProperty{
//   			IsBonus: jsii.Boolean(false),
//   			MaxPointValue: jsii.Number(123),
//   			MinPointValue: jsii.Number(123),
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
//   	},
//   	Weight: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformquestion.html
//
type CfnEvaluationForm_EvaluationFormQuestionProperty struct {
	// The type of the question.
	//
	// *Allowed values* : `NUMERIC` | `SINGLESELECT` | `TEXT`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformquestion.html#cfn-connect-evaluationform-evaluationformquestion-questiontype
	//
	QuestionType *string `field:"required" json:"questionType" yaml:"questionType"`
	// The identifier of the question. An identifier must be unique within the evaluation form.
	//
	// *Length Constraints* : Minimum length of 1. Maximum length of 40.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformquestion.html#cfn-connect-evaluationform-evaluationformquestion-refid
	//
	RefId *string `field:"required" json:"refId" yaml:"refId"`
	// The title of the question.
	//
	// *Length Constraints* : Minimum length of 1. Maximum length of 350.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformquestion.html#cfn-connect-evaluationform-evaluationformquestion-title
	//
	Title *string `field:"required" json:"title" yaml:"title"`
	// A question conditional enablement.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformquestion.html#cfn-connect-evaluationform-evaluationformquestion-enablement
	//
	Enablement interface{} `field:"optional" json:"enablement" yaml:"enablement"`
	// The instructions of the section.
	//
	// *Length Constraints* : Minimum length of 0. Maximum length of 1024.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformquestion.html#cfn-connect-evaluationform-evaluationformquestion-instructions
	//
	Instructions *string `field:"optional" json:"instructions" yaml:"instructions"`
	// Information about the metric configuration for an evaluation form question.
	//
	// Use this to associate a business outcome metric with a question.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformquestion.html#cfn-connect-evaluationform-evaluationformquestion-metricconfiguration
	//
	MetricConfiguration interface{} `field:"optional" json:"metricConfiguration" yaml:"metricConfiguration"`
	// The flag to enable not applicable answers to the question.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformquestion.html#cfn-connect-evaluationform-evaluationformquestion-notapplicableenabled
	//
	NotApplicableEnabled interface{} `field:"optional" json:"notApplicableEnabled" yaml:"notApplicableEnabled"`
	// The properties of the type of question.
	//
	// Text questions do not have to define question type properties.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformquestion.html#cfn-connect-evaluationform-evaluationformquestion-questiontypeproperties
	//
	QuestionTypeProperties interface{} `field:"optional" json:"questionTypeProperties" yaml:"questionTypeProperties"`
	// Scoring configuration for a question in an evaluation form.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformquestion.html#cfn-connect-evaluationform-evaluationformquestion-scoringconfiguration
	//
	ScoringConfiguration interface{} `field:"optional" json:"scoringConfiguration" yaml:"scoringConfiguration"`
	// The scoring weight of the section.
	//
	// *Minimum* : 0
	//
	// *Maximum* : 100.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformquestion.html#cfn-connect-evaluationform-evaluationformquestion-weight
	//
	Weight *float64 `field:"optional" json:"weight" yaml:"weight"`
}

