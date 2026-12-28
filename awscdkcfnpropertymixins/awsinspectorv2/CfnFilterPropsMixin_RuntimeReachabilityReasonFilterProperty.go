package awsinspectorv2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   runtimeReachabilityReasonFilterProperty := &RuntimeReachabilityReasonFilterProperty{
//   	Comparison: jsii.String("comparison"),
//   	Value: jsii.String("value"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-runtimereachabilityreasonfilter.html
//
type CfnFilterPropsMixin_RuntimeReachabilityReasonFilterProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-runtimereachabilityreasonfilter.html#cfn-inspectorv2-filter-runtimereachabilityreasonfilter-comparison
	//
	Comparison *string `field:"optional" json:"comparison" yaml:"comparison"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-runtimereachabilityreasonfilter.html#cfn-inspectorv2-filter-runtimereachabilityreasonfilter-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

