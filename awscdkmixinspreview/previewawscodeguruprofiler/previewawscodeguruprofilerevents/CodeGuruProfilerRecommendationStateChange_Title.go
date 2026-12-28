package previewawscodeguruprofilerevents


// Type definition for Title.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codeguruprofiler_events } from '@aws-cdk/mixins-preview/aws-codeguruprofiler';
//   const title: codeguruprofiler_events.CodeGuruProfilerRecommendationStateChange.Title = {
//     value: ['value'],
//   };
//
// Experimental.
type CodeGuruProfilerRecommendationStateChange_Title struct {
	// value property.
	//
	// Specify an array of string values to match this event if the actual value of value is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Value *[]*string `field:"optional" json:"value" yaml:"value"`
}

