package awsconnect


// A single pre-evaluation filter condition.
//
// Specifies a resource type, filter type, key, value, and operator to match against a resource attribute.
//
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
	// The key of the attribute to filter on.
	//
	// For tag filters, this is the tag key.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-filterkey
	//
	FilterKey *string `field:"optional" json:"filterKey" yaml:"filterKey"`
	// The type of filter to apply.
	//
	// Valid values: ``TAG``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-filtertype
	//
	FilterType *string `field:"optional" json:"filterType" yaml:"filterType"`
	// The value to match against.
	//
	// For tag filters, this is the tag value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-filtervalue
	//
	FilterValue *string `field:"optional" json:"filterValue" yaml:"filterValue"`
	// The comparison operator for the filter condition.
	//
	// Valid values: ``EQUALS``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-operator
	//
	Operator *string `field:"optional" json:"operator" yaml:"operator"`
	// The type of resource to filter on.
	//
	// Valid values:
	//   +  ``CONTACT`` - Filter on attributes of the contact, such as tags assigned to the contact.
	//   +  ``CONTACT_EVALUATION`` - Filter on attributes of the contact evaluation, such as tags assigned to the contact evaluation, for rules triggered on the ``OnContactEvaluationSubmit`` event source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-preevaluationfilter.html#cfn-connect-rule-preevaluationfilter-resourcetype
	//
	ResourceType *string `field:"optional" json:"resourceType" yaml:"resourceType"`
}

