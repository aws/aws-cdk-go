package awsquicksight


// The data options for an axis.
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//
//   declare const dataDriven: any;
//   const axisDataOptionsProperty: quicksight.CfnDashboardPropsMixin.AxisDataOptionsProperty = {
//     dateAxisOptions: {
//       missingDateVisibility: 'missingDateVisibility',
//     },
//     numericAxisOptions: {
//       range: {
//         dataDriven: dataDriven,
//         minMax: {
//           maximum: 123,
//           minimum: 123,
//         },
//       },
//       scale: {
//         linear: {
//           stepCount: 123,
//           stepSize: 123,
//         },
//         logarithmic: {
//           base: 123,
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-axisdataoptions.html
//
type CfnDashboardPropsMixin_AxisDataOptionsProperty struct {
	// The options for an axis with a date field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-axisdataoptions.html#cfn-quicksight-dashboard-axisdataoptions-dateaxisoptions
	//
	DateAxisOptions interface{} `field:"optional" json:"dateAxisOptions" yaml:"dateAxisOptions"`
	// The options for an axis with a numeric field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-axisdataoptions.html#cfn-quicksight-dashboard-axisdataoptions-numericaxisoptions
	//
	NumericAxisOptions interface{} `field:"optional" json:"numericAxisOptions" yaml:"numericAxisOptions"`
}

