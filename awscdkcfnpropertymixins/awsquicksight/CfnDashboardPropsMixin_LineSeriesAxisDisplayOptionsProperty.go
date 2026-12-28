package awsquicksight


// The series axis configuration of a line chart.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//
//   declare const dataDriven: any;
//   const lineSeriesAxisDisplayOptionsProperty: quicksight.CfnDashboardPropsMixin.LineSeriesAxisDisplayOptionsProperty = {
//     axisOptions: {
//       axisLineVisibility: 'axisLineVisibility',
//       axisOffset: 'axisOffset',
//       dataOptions: {
//         dateAxisOptions: {
//           missingDateVisibility: 'missingDateVisibility',
//         },
//         numericAxisOptions: {
//           range: {
//             dataDriven: dataDriven,
//             minMax: {
//               maximum: 123,
//               minimum: 123,
//             },
//           },
//           scale: {
//             linear: {
//               stepCount: 123,
//               stepSize: 123,
//             },
//             logarithmic: {
//               base: 123,
//             },
//           },
//         },
//       },
//       gridLineVisibility: 'gridLineVisibility',
//       scrollbarOptions: {
//         visibility: 'visibility',
//         visibleRange: {
//           percentRange: {
//             from: 123,
//             to: 123,
//           },
//         },
//       },
//       tickLabelOptions: {
//         labelOptions: {
//           customLabel: 'customLabel',
//           fontConfiguration: {
//             fontColor: 'fontColor',
//             fontDecoration: 'fontDecoration',
//             fontFamily: 'fontFamily',
//             fontSize: {
//               absolute: 'absolute',
//               relative: 'relative',
//             },
//             fontStyle: 'fontStyle',
//             fontWeight: {
//               name: 'name',
//             },
//           },
//           visibility: 'visibility',
//         },
//         rotationAngle: 123,
//       },
//     },
//     missingDataConfigurations: [{
//       treatmentOption: 'treatmentOption',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-lineseriesaxisdisplayoptions.html
//
type CfnDashboardPropsMixin_LineSeriesAxisDisplayOptionsProperty struct {
	// The options that determine the presentation of the line series axis.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-lineseriesaxisdisplayoptions.html#cfn-quicksight-dashboard-lineseriesaxisdisplayoptions-axisoptions
	//
	AxisOptions interface{} `field:"optional" json:"axisOptions" yaml:"axisOptions"`
	// The configuration options that determine how missing data is treated during the rendering of a line chart.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-lineseriesaxisdisplayoptions.html#cfn-quicksight-dashboard-lineseriesaxisdisplayoptions-missingdataconfigurations
	//
	MissingDataConfigurations interface{} `field:"optional" json:"missingDataConfigurations" yaml:"missingDataConfigurations"`
}

