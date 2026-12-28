package previewawscloudwatchevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.cloudwatch@CloudWatchAlarmStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as cloudwatch_events } from '@aws-cdk/mixins-preview/aws-cloudwatch';
//   const cloudWatchAlarmStateChangeProps: cloudwatch_events.CloudWatchAlarmStateChange.CloudWatchAlarmStateChangeProps = {
//     alarmName: ['alarmName'],
//     configuration: {
//       actionsSuppressor: ['actionsSuppressor'],
//       actionsSuppressorExtensionPeriod: ['actionsSuppressorExtensionPeriod'],
//       actionsSuppressorWaitPeriod: ['actionsSuppressorWaitPeriod'],
//       alarmRule: ['alarmRule'],
//       description: ['description'],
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
//     },
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     previousState: {
//       actionsSuppressedBy: ['actionsSuppressedBy'],
//       actionsSuppressedReason: ['actionsSuppressedReason'],
//       evaluationState: ['evaluationState'],
//       reason: ['reason'],
//       reasonData: ['reasonData'],
//       timestamp: ['timestamp'],
//       value: ['value'],
//     },
//     state: {
//       actionsSuppressedBy: ['actionsSuppressedBy'],
//       actionsSuppressedReason: ['actionsSuppressedReason'],
//       evaluationState: ['evaluationState'],
//       reason: ['reason'],
//       reasonData: ['reasonData'],
//       timestamp: ['timestamp'],
//       value: ['value'],
//     },
//   };
//
// Experimental.
type CloudWatchAlarmStateChange_CloudWatchAlarmStateChangeProps struct {
	// alarmName property.
	//
	// Specify an array of string values to match this event if the actual value of alarmName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Alarm reference.
	//
	// Experimental.
	AlarmName *[]*string `field:"optional" json:"alarmName" yaml:"alarmName"`
	// configuration property.
	//
	// Specify an array of string values to match this event if the actual value of configuration is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Configuration *CloudWatchAlarmStateChange_Configuration `field:"optional" json:"configuration" yaml:"configuration"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// previousState property.
	//
	// Specify an array of string values to match this event if the actual value of previousState is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PreviousState *CloudWatchAlarmStateChange_State `field:"optional" json:"previousState" yaml:"previousState"`
	// state property.
	//
	// Specify an array of string values to match this event if the actual value of state is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	State *CloudWatchAlarmStateChange_State `field:"optional" json:"state" yaml:"state"`
}

