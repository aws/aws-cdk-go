package awsquicksight


// The forecast configuration that is used in a line chart's display properties.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const forecastConfigurationProperty: quicksight.CfnDashboardPropsMixin.ForecastConfigurationProperty = {
//     forecastProperties: {
//       lowerBoundary: 123,
//       periodsBackward: 123,
//       periodsForward: 123,
//       predictionInterval: 123,
//       seasonality: 123,
//       upperBoundary: 123,
//     },
//     scenario: {
//       whatIfPointScenario: {
//         date: 'date',
//         value: 123,
//       },
//       whatIfRangeScenario: {
//         endDate: 'endDate',
//         startDate: 'startDate',
//         value: 123,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-forecastconfiguration.html
//
type CfnDashboardPropsMixin_ForecastConfigurationProperty struct {
	// The forecast properties setup of a forecast in the line chart.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-forecastconfiguration.html#cfn-quicksight-dashboard-forecastconfiguration-forecastproperties
	//
	ForecastProperties interface{} `field:"optional" json:"forecastProperties" yaml:"forecastProperties"`
	// The forecast scenario of a forecast in the line chart.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-forecastconfiguration.html#cfn-quicksight-dashboard-forecastconfiguration-scenario
	//
	Scenario interface{} `field:"optional" json:"scenario" yaml:"scenario"`
}

