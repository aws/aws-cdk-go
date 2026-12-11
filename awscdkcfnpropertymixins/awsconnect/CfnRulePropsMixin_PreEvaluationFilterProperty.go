package awsconnect


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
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
type CfnRulePropsMixin_PreEvaluationFilterProperty struct {
	// The key of the filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-filterkey
	//
	FilterKey *string `field:"optional" json:"filterKey" yaml:"filterKey"`
	// The type of the filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-filtertype
	//
	FilterType *string `field:"optional" json:"filterType" yaml:"filterType"`
	// The value of the filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-filtervalue
	//
	FilterValue *string `field:"optional" json:"filterValue" yaml:"filterValue"`
	// The comparison operator for the filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-operator
	//
	Operator *string `field:"optional" json:"operator" yaml:"operator"`
	// The type of resource the filter applies to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-resourcetype
	//
	ResourceType *string `field:"optional" json:"resourceType" yaml:"resourceType"`
}

