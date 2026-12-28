package previewawsdevopsguruevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.devopsguru@DevOpsGuruInsightClosed event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as devopsguru_events } from '@aws-cdk/mixins-preview/aws-devopsguru';
//   const devOpsGuruInsightClosedProps: devopsguru_events.DevOpsGuruInsightClosed.DevOpsGuruInsightClosedProps = {
//     accountId: ['accountId'],
//     anomalies: [{
//       anomalyResources: [{
//         name: ['name'],
//         type: ['type'],
//       }],
//       anomalySeverity: ['anomalySeverity'],
//       associatedResourceArns: ['associatedResourceArns'],
//       closeTime: ['closeTime'],
//       closeTimeIso: ['closeTimeIso'],
//       description: ['description'],
//       earliestImpactTime: ['earliestImpactTime'],
//       earliestImpactTimeIso: ['earliestImpactTimeIso'],
//       endTime: ['endTime'],
//       endTimeIso: ['endTimeIso'],
//       id: ['id'],
//       latestImpactTime: ['latestImpactTime'],
//       latestImpactTimeIso: ['latestImpactTimeIso'],
//       limit: ['limit'],
//       openTime: ['openTime'],
//       openTimeIso: ['openTimeIso'],
//       sourceDetails: [{
//         dataIdentifiers: {
//           alarmCondition: {
//             detectionBand: ['detectionBand'],
//             referenceValue: {
//               comparisonOperator: ['comparisonOperator'],
//               datapointsToAlarm: ['datapointsToAlarm'],
//               evaluationPeriod: ['evaluationPeriod'],
//               threshold: ['threshold'],
//             },
//           },
//           dimensions: [{
//             name: ['name'],
//             value: ['value'],
//           }],
//           metricDisplayName: ['metricDisplayName'],
//           metricQuery: {
//             groupBy: {
//               dimensions: ['dimensions'],
//               group: ['group'],
//             },
//             metric: ['metric'],
//           },
//           name: ['name'],
//           namespace: ['namespace'],
//           period: ['period'],
//           resourceId: ['resourceId'],
//           resourceType: ['resourceType'],
//           stat: ['stat'],
//           unit: ['unit'],
//         },
//         dataSource: ['dataSource'],
//         dataSourceDetail: ['dataSourceDetail'],
//       }],
//       sourceMetadata: {
//         source: ['source'],
//         sourceResourceArn: ['sourceResourceArn'],
//         sourceResourceType: ['sourceResourceType'],
//       },
//       startTime: ['startTime'],
//       startTimeIso: ['startTimeIso'],
//       type: ['type'],
//     }],
//     endTime: ['endTime'],
//     endTimeIso: ['endTimeIso'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     insightDescription: ['insightDescription'],
//     insightId: ['insightId'],
//     insightName: ['insightName'],
//     insightSeverity: ['insightSeverity'],
//     insightType: ['insightType'],
//     insightUrl: ['insightUrl'],
//     messageType: ['messageType'],
//     region: ['region'],
//     resourceCollection: {
//       cloudFormation: {
//         stackNames: ['stackNames'],
//       },
//       tags: [{
//         appBoundaryKey: ['appBoundaryKey'],
//         tagValues: ['tagValues'],
//       }],
//     },
//     startTime: ['startTime'],
//     startTimeIso: ['startTimeIso'],
//   };
//
// Experimental.
type DevOpsGuruInsightClosed_DevOpsGuruInsightClosedProps struct {
	// accountId property.
	//
	// Specify an array of string values to match this event if the actual value of accountId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AccountId *[]*string `field:"optional" json:"accountId" yaml:"accountId"`
	// anomalies property.
	//
	// Specify an array of string values to match this event if the actual value of anomalies is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Anomalies *[]*DevOpsGuruInsightClosed_Anomaly `field:"optional" json:"anomalies" yaml:"anomalies"`
	// endTime property.
	//
	// Specify an array of string values to match this event if the actual value of endTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EndTime *[]*string `field:"optional" json:"endTime" yaml:"endTime"`
	// endTimeISO property.
	//
	// Specify an array of string values to match this event if the actual value of endTimeISO is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EndTimeIso *[]*string `field:"optional" json:"endTimeIso" yaml:"endTimeIso"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// insightDescription property.
	//
	// Specify an array of string values to match this event if the actual value of insightDescription is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InsightDescription *[]*string `field:"optional" json:"insightDescription" yaml:"insightDescription"`
	// insightId property.
	//
	// Specify an array of string values to match this event if the actual value of insightId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InsightId *[]*string `field:"optional" json:"insightId" yaml:"insightId"`
	// insightName property.
	//
	// Specify an array of string values to match this event if the actual value of insightName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InsightName *[]*string `field:"optional" json:"insightName" yaml:"insightName"`
	// insightSeverity property.
	//
	// Specify an array of string values to match this event if the actual value of insightSeverity is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InsightSeverity *[]*string `field:"optional" json:"insightSeverity" yaml:"insightSeverity"`
	// insightType property.
	//
	// Specify an array of string values to match this event if the actual value of insightType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InsightType *[]*string `field:"optional" json:"insightType" yaml:"insightType"`
	// insightUrl property.
	//
	// Specify an array of string values to match this event if the actual value of insightUrl is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InsightUrl *[]*string `field:"optional" json:"insightUrl" yaml:"insightUrl"`
	// messageType property.
	//
	// Specify an array of string values to match this event if the actual value of messageType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MessageType *[]*string `field:"optional" json:"messageType" yaml:"messageType"`
	// region property.
	//
	// Specify an array of string values to match this event if the actual value of region is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Region *[]*string `field:"optional" json:"region" yaml:"region"`
	// resourceCollection property.
	//
	// Specify an array of string values to match this event if the actual value of resourceCollection is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResourceCollection *DevOpsGuruInsightClosed_ResourceCollection `field:"optional" json:"resourceCollection" yaml:"resourceCollection"`
	// startTime property.
	//
	// Specify an array of string values to match this event if the actual value of startTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StartTime *[]*string `field:"optional" json:"startTime" yaml:"startTime"`
	// startTimeISO property.
	//
	// Specify an array of string values to match this event if the actual value of startTimeISO is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StartTimeIso *[]*string `field:"optional" json:"startTimeIso" yaml:"startTimeIso"`
}

