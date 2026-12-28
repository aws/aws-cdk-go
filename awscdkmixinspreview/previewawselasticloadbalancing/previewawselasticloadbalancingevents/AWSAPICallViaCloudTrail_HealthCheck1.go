package previewawselasticloadbalancingevents


// Type definition for HealthCheck_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as elasticloadbalancing_events } from '@aws-cdk/mixins-preview/aws-elasticloadbalancing';
//   const healthCheck1: elasticloadbalancing_events.AWSAPICallViaCloudTrail.HealthCheck1 = {
//     healthyThreshold: ['healthyThreshold'],
//     interval: ['interval'],
//     target: ['target'],
//     timeout: ['timeout'],
//     unhealthyThreshold: ['unhealthyThreshold'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_HealthCheck1 struct {
	// healthyThreshold property.
	//
	// Specify an array of string values to match this event if the actual value of healthyThreshold is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HealthyThreshold *[]*string `field:"optional" json:"healthyThreshold" yaml:"healthyThreshold"`
	// interval property.
	//
	// Specify an array of string values to match this event if the actual value of interval is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Interval *[]*string `field:"optional" json:"interval" yaml:"interval"`
	// target property.
	//
	// Specify an array of string values to match this event if the actual value of target is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Target *[]*string `field:"optional" json:"target" yaml:"target"`
	// timeout property.
	//
	// Specify an array of string values to match this event if the actual value of timeout is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Timeout *[]*string `field:"optional" json:"timeout" yaml:"timeout"`
	// unhealthyThreshold property.
	//
	// Specify an array of string values to match this event if the actual value of unhealthyThreshold is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnhealthyThreshold *[]*string `field:"optional" json:"unhealthyThreshold" yaml:"unhealthyThreshold"`
}

