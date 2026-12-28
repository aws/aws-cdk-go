package previewawsautoscalingevents


// Type definition for RequestParametersItem_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as autoscaling_events } from '@aws-cdk/mixins-preview/aws-autoscaling';
//   const requestParametersItem1: autoscaling_events.AWSAPICallViaCloudTrail.RequestParametersItem1 = {
//     metricIntervalLowerBound: ['metricIntervalLowerBound'],
//     scalingAdjustment: ['scalingAdjustment'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParametersItem1 struct {
	// metricIntervalLowerBound property.
	//
	// Specify an array of string values to match this event if the actual value of metricIntervalLowerBound is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MetricIntervalLowerBound *[]*string `field:"optional" json:"metricIntervalLowerBound" yaml:"metricIntervalLowerBound"`
	// scalingAdjustment property.
	//
	// Specify an array of string values to match this event if the actual value of scalingAdjustment is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScalingAdjustment *[]*string `field:"optional" json:"scalingAdjustment" yaml:"scalingAdjustment"`
}

