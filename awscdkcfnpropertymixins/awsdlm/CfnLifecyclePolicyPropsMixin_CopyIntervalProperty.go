package awsdlm


// **[Multi-Availability Zone policies only]** Specifies how often the policy copies snapshots to the destination Regions.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   copyIntervalProperty := &CopyIntervalProperty{
//   	Interval: jsii.Number(123),
//   	IntervalUnit: jsii.String("intervalUnit"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dlm-lifecyclepolicy-copyinterval.html
//
type CfnLifecyclePolicyPropsMixin_CopyIntervalProperty struct {
	// The interval between cross-Region copies.
	//
	// The minimum is 1.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dlm-lifecyclepolicy-copyinterval.html#cfn-dlm-lifecyclepolicy-copyinterval-interval
	//
	Interval *float64 `field:"optional" json:"interval" yaml:"interval"`
	// The unit of time in which to measure the **Interval**.
	//
	// For example, to copy snapshots every 4 hours, specify `Interval=4` and `IntervalUnit=HOURS`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-dlm-lifecyclepolicy-copyinterval.html#cfn-dlm-lifecyclepolicy-copyinterval-intervalunit
	//
	IntervalUnit *string `field:"optional" json:"intervalUnit" yaml:"intervalUnit"`
}

