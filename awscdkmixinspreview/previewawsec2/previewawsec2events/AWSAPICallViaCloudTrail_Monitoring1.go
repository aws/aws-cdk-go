package previewawsec2events


// Type definition for Monitoring_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const monitoring1: ec2_events.AWSAPICallViaCloudTrail.Monitoring1 = {
//     state: ['state'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_Monitoring1 struct {
	// state property.
	//
	// Specify an array of string values to match this event if the actual value of state is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	State *[]*string `field:"optional" json:"state" yaml:"state"`
}

