package previewawsdevopsguruevents


// Type definition for AnomalySourceMetadata.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as devopsguru_events } from '@aws-cdk/mixins-preview/aws-devopsguru';
//   const anomalySourceMetadata: devopsguru_events.DevOpsGuruInsightSeverityUpgraded.AnomalySourceMetadata = {
//     source: ['source'],
//     sourceResourceArn: ['sourceResourceArn'],
//     sourceResourceType: ['sourceResourceType'],
//   };
//
// Experimental.
type DevOpsGuruInsightSeverityUpgraded_AnomalySourceMetadata struct {
	// source property.
	//
	// Specify an array of string values to match this event if the actual value of source is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Source *[]*string `field:"optional" json:"source" yaml:"source"`
	// sourceResourceArn property.
	//
	// Specify an array of string values to match this event if the actual value of sourceResourceArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceResourceArn *[]*string `field:"optional" json:"sourceResourceArn" yaml:"sourceResourceArn"`
	// sourceResourceType property.
	//
	// Specify an array of string values to match this event if the actual value of sourceResourceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceResourceType *[]*string `field:"optional" json:"sourceResourceType" yaml:"sourceResourceType"`
}

