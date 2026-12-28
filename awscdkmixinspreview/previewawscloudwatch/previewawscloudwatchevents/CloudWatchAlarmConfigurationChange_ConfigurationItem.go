package previewawscloudwatchevents


// Type definition for ConfigurationItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as cloudwatch_events } from '@aws-cdk/mixins-preview/aws-cloudwatch';
//   const configurationItem: cloudwatch_events.CloudWatchAlarmConfigurationChange.ConfigurationItem = {
//     id: ['id'],
//     metricStat: {
//       metric: {
//         dimensions: ['dimensions'],
//         name: ['name'],
//         namespace: ['namespace'],
//       },
//       period: ['period'],
//       stat: ['stat'],
//     },
//     returnData: ['returnData'],
//   };
//
// Experimental.
type CloudWatchAlarmConfigurationChange_ConfigurationItem struct {
	// id property.
	//
	// Specify an array of string values to match this event if the actual value of id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Id *[]*string `field:"optional" json:"id" yaml:"id"`
	// metricStat property.
	//
	// Specify an array of string values to match this event if the actual value of metricStat is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MetricStat *CloudWatchAlarmConfigurationChange_MetricStat `field:"optional" json:"metricStat" yaml:"metricStat"`
	// returnData property.
	//
	// Specify an array of string values to match this event if the actual value of returnData is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ReturnData *[]*string `field:"optional" json:"returnData" yaml:"returnData"`
}

