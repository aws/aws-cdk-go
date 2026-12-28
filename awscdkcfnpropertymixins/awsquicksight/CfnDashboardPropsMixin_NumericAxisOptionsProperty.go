package awsquicksight


// The options for an axis with a numeric field.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//
//   declare const dataDriven: any;
//   const numericAxisOptionsProperty: quicksight.CfnDashboardPropsMixin.NumericAxisOptionsProperty = {
//     range: {
//       dataDriven: dataDriven,
//       minMax: {
//         maximum: 123,
//         minimum: 123,
//       },
//     },
//     scale: {
//       linear: {
//         stepCount: 123,
//         stepSize: 123,
//       },
//       logarithmic: {
//         base: 123,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericaxisoptions.html
//
type CfnDashboardPropsMixin_NumericAxisOptionsProperty struct {
	// The range setup of a numeric axis.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericaxisoptions.html#cfn-quicksight-dashboard-numericaxisoptions-range
	//
	Range interface{} `field:"optional" json:"range" yaml:"range"`
	// The scale setup of a numeric axis.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-numericaxisoptions.html#cfn-quicksight-dashboard-numericaxisoptions-scale
	//
	Scale interface{} `field:"optional" json:"scale" yaml:"scale"`
}

