package previewawsdevopsguruevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.devopsguru@DevOpsGuruNewRecommendationCreated event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as devopsguru_events } from '@aws-cdk/mixins-preview/aws-devopsguru';
//   const devOpsGuruNewRecommendationCreatedProps: devopsguru_events.DevOpsGuruNewRecommendationCreated.DevOpsGuruNewRecommendationCreatedProps = {
//     accountId: ['accountId'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     insightDescription: ['insightDescription'],
//     insightId: ['insightId'],
//     insightName: ['insightName'],
//     insightType: ['insightType'],
//     insightUrl: ['insightUrl'],
//     messageType: ['messageType'],
//     recommendations: [{
//       description: ['description'],
//       link: ['link'],
//       name: ['name'],
//       reason: ['reason'],
//       relatedAnomalies: [{
//         associatedResourceArns: ['associatedResourceArns'],
//         resources: [{
//           name: ['name'],
//           type: ['type'],
//         }],
//         sourceDetails: [{
//           cloudWatchMetrics: [{
//             metricName: ['metricName'],
//             namespace: ['namespace'],
//           }],
//         }],
//       }],
//       relatedEvents: [{
//         name: ['name'],
//         resources: [{
//           name: ['name'],
//           type: ['type'],
//         }],
//       }],
//     }],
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
type DevOpsGuruNewRecommendationCreated_DevOpsGuruNewRecommendationCreatedProps struct {
	// accountId property.
	//
	// Specify an array of string values to match this event if the actual value of accountId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AccountId *[]*string `field:"optional" json:"accountId" yaml:"accountId"`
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
	// recommendations property.
	//
	// Specify an array of string values to match this event if the actual value of recommendations is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Recommendations *[]*DevOpsGuruNewRecommendationCreated_Recommendation `field:"optional" json:"recommendations" yaml:"recommendations"`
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
	ResourceCollection *DevOpsGuruNewRecommendationCreated_ResourceCollection `field:"optional" json:"resourceCollection" yaml:"resourceCollection"`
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

