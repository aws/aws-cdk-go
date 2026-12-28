package previewawsdevopsguruevents


// Type definition for ResourceCollection.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as devopsguru_events } from '@aws-cdk/mixins-preview/aws-devopsguru';
//   const resourceCollection: devopsguru_events.DevOpsGuruNewRecommendationCreated.ResourceCollection = {
//     cloudFormation: {
//       stackNames: ['stackNames'],
//     },
//     tags: [{
//       appBoundaryKey: ['appBoundaryKey'],
//       tagValues: ['tagValues'],
//     }],
//   };
//
// Experimental.
type DevOpsGuruNewRecommendationCreated_ResourceCollection struct {
	// cloudFormation property.
	//
	// Specify an array of string values to match this event if the actual value of cloudFormation is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CloudFormation *DevOpsGuruNewRecommendationCreated_CloudFormation `field:"optional" json:"cloudFormation" yaml:"cloudFormation"`
	// tags property.
	//
	// Specify an array of string values to match this event if the actual value of tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *[]*DevOpsGuruNewRecommendationCreated_TagType `field:"optional" json:"tags" yaml:"tags"`
}

