package awsconnect


// Properties for a multi-select question in an evaluation form.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   evaluationFormMultiSelectQuestionPropertiesProperty := &EvaluationFormMultiSelectQuestionPropertiesProperty{
//   	Options: &[]interface{}{
//   		&EvaluationFormMultiSelectQuestionOptionProperty{
//   			RefId: jsii.String("refId"),
//   			Text: jsii.String("text"),
//
//   			// the properties below are optional
//   			AutomaticFail: jsii.Boolean(false),
//   			AutomaticFailConfiguration: &AutomaticFailConfigurationProperty{
//   				TargetSection: jsii.String("targetSection"),
//   			},
//   			PointsConfiguration: &QuestionOptionPointsConfigurationProperty{
//   				PointValue: jsii.Number(123),
//
//   				// the properties below are optional
//   				IsBonus: jsii.Boolean(false),
//   			},
//   			Score: jsii.Number(123),
//   		},
//   	},
//
//   	// the properties below are optional
//   	Automation: &EvaluationFormMultiSelectQuestionAutomationProperty{
//   		AnswerSource: &EvaluationFormQuestionAutomationAnswerSourceProperty{
//   			SourceType: jsii.String("sourceType"),
//   		},
//   		DefaultOptionRefIds: &[]*string{
//   			jsii.String("defaultOptionRefIds"),
//   		},
//   		Options: &[]interface{}{
//   			&EvaluationFormMultiSelectQuestionAutomationOptionProperty{
//   				RuleCategory: &MultiSelectQuestionRuleCategoryAutomationProperty{
//   					Category: jsii.String("category"),
//   					Condition: jsii.String("condition"),
//   					OptionRefIds: &[]*string{
//   						jsii.String("optionRefIds"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   	DisplayAs: jsii.String("displayAs"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformmultiselectquestionproperties.html
//
type CfnEvaluationForm_EvaluationFormMultiSelectQuestionPropertiesProperty struct {
	// Options available for this multi-select question.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformmultiselectquestionproperties.html#cfn-connect-evaluationform-evaluationformmultiselectquestionproperties-options
	//
	Options interface{} `field:"required" json:"options" yaml:"options"`
	// Automation configuration for this multi-select question.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformmultiselectquestionproperties.html#cfn-connect-evaluationform-evaluationformmultiselectquestionproperties-automation
	//
	Automation interface{} `field:"optional" json:"automation" yaml:"automation"`
	// Display format for the multi-select question.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-evaluationform-evaluationformmultiselectquestionproperties.html#cfn-connect-evaluationform-evaluationformmultiselectquestionproperties-displayas
	//
	DisplayAs *string `field:"optional" json:"displayAs" yaml:"displayAs"`
}

