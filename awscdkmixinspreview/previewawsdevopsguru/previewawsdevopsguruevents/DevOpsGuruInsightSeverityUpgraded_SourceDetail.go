package previewawsdevopsguruevents


// Type definition for SourceDetail.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as devopsguru_events } from '@aws-cdk/mixins-preview/aws-devopsguru';
//   const sourceDetail: devopsguru_events.DevOpsGuruInsightSeverityUpgraded.SourceDetail = {
//     dataIdentifiers: {
//       alarmCondition: {
//         detectionBand: ['detectionBand'],
//         referenceValue: {
//           comparisonOperator: ['comparisonOperator'],
//           datapointsToAlarm: ['datapointsToAlarm'],
//           evaluationPeriod: ['evaluationPeriod'],
//           threshold: ['threshold'],
//         },
//       },
//       dimensions: [{
//         name: ['name'],
//         value: ['value'],
//       }],
//       metricDisplayName: ['metricDisplayName'],
//       metricQuery: {
//         groupBy: {
//           dimensions: ['dimensions'],
//           group: ['group'],
//         },
//         metric: ['metric'],
//       },
//       name: ['name'],
//       namespace: ['namespace'],
//       period: ['period'],
//       resourceId: ['resourceId'],
//       resourceType: ['resourceType'],
//       stat: ['stat'],
//       unit: ['unit'],
//     },
//     dataSource: ['dataSource'],
//     dataSourceDetail: ['dataSourceDetail'],
//   };
//
// Experimental.
type DevOpsGuruInsightSeverityUpgraded_SourceDetail struct {
	// dataIdentifiers property.
	//
	// Specify an array of string values to match this event if the actual value of dataIdentifiers is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DataIdentifiers *DevOpsGuruInsightSeverityUpgraded_DataIdentifiers `field:"optional" json:"dataIdentifiers" yaml:"dataIdentifiers"`
	// dataSource property.
	//
	// Specify an array of string values to match this event if the actual value of dataSource is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DataSource *[]*string `field:"optional" json:"dataSource" yaml:"dataSource"`
	// dataSourceDetail property.
	//
	// Specify an array of string values to match this event if the actual value of dataSourceDetail is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DataSourceDetail *[]*string `field:"optional" json:"dataSourceDetail" yaml:"dataSourceDetail"`
}

