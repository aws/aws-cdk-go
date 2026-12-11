package awsconnect


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   preEvaluationFilterProperty := &PreEvaluationFilterProperty{
//   	FilterKey: jsii.String("filterKey"),
//   	FilterType: jsii.String("filterType"),
//   	FilterValue: jsii.String("filterValue"),
//   	Operator: jsii.String("operator"),
//   	ResourceType: jsii.String("resourceType"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html
//
type CfnRule_PreEvaluationFilterProperty struct {
	// The key of the filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-filterkey
	//
	FilterKey *string `field:"required" json:"filterKey" yaml:"filterKey"`
	// The type of the filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-filtertype
	//
	FilterType *string `field:"required" json:"filterType" yaml:"filterType"`
	// The value of the filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-filtervalue
	//
	FilterValue *string `field:"required" json:"filterValue" yaml:"filterValue"`
	// The comparison operator for the filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-operator
	//
	Operator *string `field:"required" json:"operator" yaml:"operator"`
	// The type of resource the filter applies to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-resourcetype
	//
	ResourceType *string `field:"required" json:"resourceType" yaml:"resourceType"`
}

