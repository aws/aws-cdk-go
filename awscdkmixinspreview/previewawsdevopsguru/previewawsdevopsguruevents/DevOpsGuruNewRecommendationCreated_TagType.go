package previewawsdevopsguruevents


// Type definition for Tag.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as devopsguru_events } from '@aws-cdk/mixins-preview/aws-devopsguru';
//   const tagType: devopsguru_events.DevOpsGuruNewRecommendationCreated.TagType = {
//     appBoundaryKey: ['appBoundaryKey'],
//     tagValues: ['tagValues'],
//   };
//
// Experimental.
type DevOpsGuruNewRecommendationCreated_TagType struct {
	// appBoundaryKey property.
	//
	// Specify an array of string values to match this event if the actual value of appBoundaryKey is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AppBoundaryKey *[]*string `field:"optional" json:"appBoundaryKey" yaml:"appBoundaryKey"`
	// tagValues property.
	//
	// Specify an array of string values to match this event if the actual value of tagValues is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TagValues *[]*string `field:"optional" json:"tagValues" yaml:"tagValues"`
}

