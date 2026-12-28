package awsquicksight


// The color configuration of a waterfall visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const waterfallChartColorConfigurationProperty: quicksight.CfnDashboardPropsMixin.WaterfallChartColorConfigurationProperty = {
//     groupColorConfiguration: {
//       negativeBarColor: 'negativeBarColor',
//       positiveBarColor: 'positiveBarColor',
//       totalBarColor: 'totalBarColor',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-waterfallchartcolorconfiguration.html
//
type CfnDashboardPropsMixin_WaterfallChartColorConfigurationProperty struct {
	// The color configuration for individual groups within a waterfall visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-waterfallchartcolorconfiguration.html#cfn-quicksight-dashboard-waterfallchartcolorconfiguration-groupcolorconfiguration
	//
	GroupColorConfiguration interface{} `field:"optional" json:"groupColorConfiguration" yaml:"groupColorConfiguration"`
}

