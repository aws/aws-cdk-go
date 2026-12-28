package previewawscloudwatchevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.cloudwatch@CloudWatchAlarmConfigurationChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as cloudwatch_events } from '@aws-cdk/mixins-preview/aws-cloudwatch';
//   const cloudWatchAlarmConfigurationChangeProps: cloudwatch_events.CloudWatchAlarmConfigurationChange.CloudWatchAlarmConfigurationChangeProps = {
//     alarmName: ['alarmName'],
//     configuration: {
//       actionsEnabled: ['actionsEnabled'],
//       actionsSuppressor: ['actionsSuppressor'],
//       actionsSuppressorExtensionPeriod: ['actionsSuppressorExtensionPeriod'],
//       actionsSuppressorWaitPeriod: ['actionsSuppressorWaitPeriod'],
//       alarmActions: ['alarmActions'],
//       alarmName: ['alarmName'],
//       alarmRule: ['alarmRule'],
//       comparisonOperator: ['comparisonOperator'],
//       datapointsToAlarm: ['datapointsToAlarm'],
//       description: ['description'],
//       evaluateLowSampleCountPercentile: ['evaluateLowSampleCountPercentile'],
//       evaluationPeriods: ['evaluationPeriods'],
//       insufficientDataActions: ['insufficientDataActions'],
//       metrics: [{
//         id: ['id'],
//         metricStat: {
//           metric: {
//             dimensions: ['dimensions'],
//             name: ['name'],
//             namespace: ['namespace'],
//           },
//           period: ['period'],
//           stat: ['stat'],
//         },
//         returnData: ['returnData'],
//       }],
//       okActions: ['okActions'],
//       threshold: ['threshold'],
//       timestamp: ['timestamp'],
//       treatMissingData: ['treatMissingData'],
//     },
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     operation: ['operation'],
//     state: {
//       actionsSuppressedBy: ['actionsSuppressedBy'],
//       evaluationState: ['evaluationState'],
//       reason: ['reason'],
//       reasonData: ['reasonData'],
//       timestamp: ['timestamp'],
//       value: ['value'],
//     },
//   };
//
// Experimental.
type CloudWatchAlarmConfigurationChange_CloudWatchAlarmConfigurationChangeProps struct {
	// alarmName property.
	//
	// Specify an array of string values to match this event if the actual value of alarmName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AlarmName *[]*string `field:"optional" json:"alarmName" yaml:"alarmName"`
	// configuration property.
	//
	// Specify an array of string values to match this event if the actual value of configuration is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Configuration *CloudWatchAlarmConfigurationChange_Configuration `field:"optional" json:"configuration" yaml:"configuration"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// operation property.
	//
	// Specify an array of string values to match this event if the actual value of operation is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Operation *[]*string `field:"optional" json:"operation" yaml:"operation"`
	// state property.
	//
	// Specify an array of string values to match this event if the actual value of state is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	State *CloudWatchAlarmConfigurationChange_State `field:"optional" json:"state" yaml:"state"`
}

