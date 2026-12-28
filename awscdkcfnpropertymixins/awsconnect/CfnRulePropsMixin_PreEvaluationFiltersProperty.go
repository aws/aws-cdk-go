package awsconnect


// The pre-evaluation filters for a rule, that restrict a rule to be applied to only certain resources based on the resource's attributes, such as tags assigned to a contact.
//
// The pre-evaluation filters are applied even before rule conditions are evaluated and are used to enforce tag-based-access-control while applying rules.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   preEvaluationFiltersProperty := &PreEvaluationFiltersProperty{
//   	AndConditions: &[]interface{}{
//   		&PreEvaluationFilterProperty{
//   			FilterKey: jsii.String("filterKey"),
//   			FilterType: jsii.String("filterType"),
//   			FilterValue: jsii.String("filterValue"),
//   			Operator: jsii.String("operator"),
//   			ResourceType: jsii.String("resourceType"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilters.html
//
type CfnRulePropsMixin_PreEvaluationFiltersProperty struct {
	// A list of conditions that the rule evaluates together using AND logic.
	//
	// All conditions must be met for the event to be evaluated by the rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilters.html#cfn-connect-rule-preevaluationfilters-andconditions
	//
	AndConditions interface{} `field:"optional" json:"andConditions" yaml:"andConditions"`
}

