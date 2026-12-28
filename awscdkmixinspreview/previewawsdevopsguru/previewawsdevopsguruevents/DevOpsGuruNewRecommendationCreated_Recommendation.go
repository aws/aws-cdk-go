package previewawsdevopsguruevents


// Type definition for Recommendation.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as devopsguru_events } from '@aws-cdk/mixins-preview/aws-devopsguru';
//   const recommendation: devopsguru_events.DevOpsGuruNewRecommendationCreated.Recommendation = {
//     description: ['description'],
//     link: ['link'],
//     name: ['name'],
//     reason: ['reason'],
//     relatedAnomalies: [{
//       associatedResourceArns: ['associatedResourceArns'],
//       resources: [{
//         name: ['name'],
//         type: ['type'],
//       }],
//       sourceDetails: [{
//         cloudWatchMetrics: [{
//           metricName: ['metricName'],
//           namespace: ['namespace'],
//         }],
//       }],
//     }],
//     relatedEvents: [{
//       name: ['name'],
//       resources: [{
//         name: ['name'],
//         type: ['type'],
//       }],
//     }],
//   };
//
// Experimental.
type DevOpsGuruNewRecommendationCreated_Recommendation struct {
	// description property.
	//
	// Specify an array of string values to match this event if the actual value of description is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Description *[]*string `field:"optional" json:"description" yaml:"description"`
	// link property.
	//
	// Specify an array of string values to match this event if the actual value of link is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Link *[]*string `field:"optional" json:"link" yaml:"link"`
	// name property.
	//
	// Specify an array of string values to match this event if the actual value of name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Name *[]*string `field:"optional" json:"name" yaml:"name"`
	// reason property.
	//
	// Specify an array of string values to match this event if the actual value of reason is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Reason *[]*string `field:"optional" json:"reason" yaml:"reason"`
	// relatedAnomalies property.
	//
	// Specify an array of string values to match this event if the actual value of relatedAnomalies is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RelatedAnomalies *[]*DevOpsGuruNewRecommendationCreated_RelatedAnomaly `field:"optional" json:"relatedAnomalies" yaml:"relatedAnomalies"`
	// relatedEvents property.
	//
	// Specify an array of string values to match this event if the actual value of relatedEvents is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RelatedEvents *[]*DevOpsGuruNewRecommendationCreated_RelatedEvent `field:"optional" json:"relatedEvents" yaml:"relatedEvents"`
}

