package awsinspectorv2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   runtimeReachabilityFilterProperty := &RuntimeReachabilityFilterProperty{
//   	Comparison: jsii.String("comparison"),
//   	Value: jsii.String("value"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-runtimereachabilityfilter.html
//
type CfnFilterPropsMixin_RuntimeReachabilityFilterProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-runtimereachabilityfilter.html#cfn-inspectorv2-filter-runtimereachabilityfilter-comparison
	//
	Comparison *string `field:"optional" json:"comparison" yaml:"comparison"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-runtimereachabilityfilter.html#cfn-inspectorv2-filter-runtimereachabilityfilter-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

