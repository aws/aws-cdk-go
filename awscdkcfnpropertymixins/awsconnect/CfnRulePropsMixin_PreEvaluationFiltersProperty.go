package awsconnect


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
	// A list of filter conditions that are combined with AND logic.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilters.html#cfn-connect-rule-preevaluationfilters-andconditions
	//
	AndConditions interface{} `field:"optional" json:"andConditions" yaml:"andConditions"`
}

