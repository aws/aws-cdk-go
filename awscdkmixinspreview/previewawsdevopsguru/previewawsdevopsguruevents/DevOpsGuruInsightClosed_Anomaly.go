package previewawsdevopsguruevents


// Type definition for Anomaly.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as devopsguru_events } from '@aws-cdk/mixins-preview/aws-devopsguru';
//   const anomaly: devopsguru_events.DevOpsGuruInsightClosed.Anomaly = {
//     anomalyResources: [{
//       name: ['name'],
//       type: ['type'],
//     }],
//     anomalySeverity: ['anomalySeverity'],
//     associatedResourceArns: ['associatedResourceArns'],
//     closeTime: ['closeTime'],
//     closeTimeIso: ['closeTimeIso'],
//     description: ['description'],
//     earliestImpactTime: ['earliestImpactTime'],
//     earliestImpactTimeIso: ['earliestImpactTimeIso'],
//     endTime: ['endTime'],
//     endTimeIso: ['endTimeIso'],
//     id: ['id'],
//     latestImpactTime: ['latestImpactTime'],
//     latestImpactTimeIso: ['latestImpactTimeIso'],
//     limit: ['limit'],
//     openTime: ['openTime'],
//     openTimeIso: ['openTimeIso'],
//     sourceDetails: [{
//       dataIdentifiers: {
//         alarmCondition: {
//           detectionBand: ['detectionBand'],
//           referenceValue: {
//             comparisonOperator: ['comparisonOperator'],
//             datapointsToAlarm: ['datapointsToAlarm'],
//             evaluationPeriod: ['evaluationPeriod'],
//             threshold: ['threshold'],
//           },
//         },
//         dimensions: [{
//           name: ['name'],
//           value: ['value'],
//         }],
//         metricDisplayName: ['metricDisplayName'],
//         metricQuery: {
//           groupBy: {
//             dimensions: ['dimensions'],
//             group: ['group'],
//           },
//           metric: ['metric'],
//         },
//         name: ['name'],
//         namespace: ['namespace'],
//         period: ['period'],
//         resourceId: ['resourceId'],
//         resourceType: ['resourceType'],
//         stat: ['stat'],
//         unit: ['unit'],
//       },
//       dataSource: ['dataSource'],
//       dataSourceDetail: ['dataSourceDetail'],
//     }],
//     sourceMetadata: {
//       source: ['source'],
//       sourceResourceArn: ['sourceResourceArn'],
//       sourceResourceType: ['sourceResourceType'],
//     },
//     startTime: ['startTime'],
//     startTimeIso: ['startTimeIso'],
//     type: ['type'],
//   };
//
// Experimental.
type DevOpsGuruInsightClosed_Anomaly struct {
	// anomalyResources property.
	//
	// Specify an array of string values to match this event if the actual value of anomalyResources is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AnomalyResources *[]*DevOpsGuruInsightClosed_AnomalyResource `field:"optional" json:"anomalyResources" yaml:"anomalyResources"`
	// anomalySeverity property.
	//
	// Specify an array of string values to match this event if the actual value of anomalySeverity is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AnomalySeverity *[]*string `field:"optional" json:"anomalySeverity" yaml:"anomalySeverity"`
	// associatedResourceArns property.
	//
	// Specify an array of string values to match this event if the actual value of associatedResourceArns is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AssociatedResourceArns *[]*string `field:"optional" json:"associatedResourceArns" yaml:"associatedResourceArns"`
	// closeTime property.
	//
	// Specify an array of string values to match this event if the actual value of closeTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CloseTime *[]*string `field:"optional" json:"closeTime" yaml:"closeTime"`
	// closeTimeISO property.
	//
	// Specify an array of string values to match this event if the actual value of closeTimeISO is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CloseTimeIso *[]*string `field:"optional" json:"closeTimeIso" yaml:"closeTimeIso"`
	// description property.
	//
	// Specify an array of string values to match this event if the actual value of description is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Description *[]*string `field:"optional" json:"description" yaml:"description"`
	// earliestImpactTime property.
	//
	// Specify an array of string values to match this event if the actual value of earliestImpactTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EarliestImpactTime *[]*string `field:"optional" json:"earliestImpactTime" yaml:"earliestImpactTime"`
	// earliestImpactTimeISO property.
	//
	// Specify an array of string values to match this event if the actual value of earliestImpactTimeISO is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EarliestImpactTimeIso *[]*string `field:"optional" json:"earliestImpactTimeIso" yaml:"earliestImpactTimeIso"`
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
	// id property.
	//
	// Specify an array of string values to match this event if the actual value of id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Id *[]*string `field:"optional" json:"id" yaml:"id"`
	// latestImpactTime property.
	//
	// Specify an array of string values to match this event if the actual value of latestImpactTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LatestImpactTime *[]*string `field:"optional" json:"latestImpactTime" yaml:"latestImpactTime"`
	// latestImpactTimeISO property.
	//
	// Specify an array of string values to match this event if the actual value of latestImpactTimeISO is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LatestImpactTimeIso *[]*string `field:"optional" json:"latestImpactTimeIso" yaml:"latestImpactTimeIso"`
	// limit property.
	//
	// Specify an array of string values to match this event if the actual value of limit is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Limit *[]*string `field:"optional" json:"limit" yaml:"limit"`
	// openTime property.
	//
	// Specify an array of string values to match this event if the actual value of openTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OpenTime *[]*string `field:"optional" json:"openTime" yaml:"openTime"`
	// openTimeISO property.
	//
	// Specify an array of string values to match this event if the actual value of openTimeISO is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OpenTimeIso *[]*string `field:"optional" json:"openTimeIso" yaml:"openTimeIso"`
	// sourceDetails property.
	//
	// Specify an array of string values to match this event if the actual value of sourceDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceDetails *[]*DevOpsGuruInsightClosed_SourceDetail `field:"optional" json:"sourceDetails" yaml:"sourceDetails"`
	// sourceMetadata property.
	//
	// Specify an array of string values to match this event if the actual value of sourceMetadata is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceMetadata *DevOpsGuruInsightClosed_AnomalySourceMetadata `field:"optional" json:"sourceMetadata" yaml:"sourceMetadata"`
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
	// type property.
	//
	// Specify an array of string values to match this event if the actual value of type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Type *[]*string `field:"optional" json:"type" yaml:"type"`
}

