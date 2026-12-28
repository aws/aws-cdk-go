package awsinspectorv2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   purlQualifierFilterProperty := &PurlQualifierFilterProperty{
//   	Comparison: jsii.String("comparison"),
//   	Key: jsii.String("key"),
//
//   	// the properties below are optional
//   	Value: jsii.String("value"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-purlqualifierfilter.html
//
type CfnFilter_PurlQualifierFilterProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-purlqualifierfilter.html#cfn-inspectorv2-filter-purlqualifierfilter-comparison
	//
	Comparison *string `field:"required" json:"comparison" yaml:"comparison"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-purlqualifierfilter.html#cfn-inspectorv2-filter-purlqualifierfilter-key
	//
	Key *string `field:"required" json:"key" yaml:"key"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-filter-purlqualifierfilter.html#cfn-inspectorv2-filter-purlqualifierfilter-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

