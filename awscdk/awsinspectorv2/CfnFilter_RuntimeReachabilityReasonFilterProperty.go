package awsinspectorv2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   runtimeReachabilityReasonFilterProperty := &RuntimeReachabilityReasonFilterProperty{
//   	Comparison: jsii.String("comparison"),
//   	Value: jsii.String("value"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-runtimereachabilityreasonfilter.html
//
type CfnFilter_RuntimeReachabilityReasonFilterProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-runtimereachabilityreasonfilter.html#cfn-inspectorv2-filter-runtimereachabilityreasonfilter-comparison
	//
	Comparison *string `field:"required" json:"comparison" yaml:"comparison"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-runtimereachabilityreasonfilter.html#cfn-inspectorv2-filter-runtimereachabilityreasonfilter-value
	//
	Value *string `field:"required" json:"value" yaml:"value"`
}

