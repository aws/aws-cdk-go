package previewawsec2events


// Type definition for InstancesSet_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const instancesSet1: ec2_events.AWSAPICallViaCloudTrail.InstancesSet1 = {
//     items: [{
//       imageId: ['imageId'],
//       instanceId: ['instanceId'],
//       maxCount: ['maxCount'],
//       minCount: ['minCount'],
//     }],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_InstancesSet1 struct {
	// items property.
	//
	// Specify an array of string values to match this event if the actual value of items is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Items *[]*AWSAPICallViaCloudTrail_InstancesSet1Item `field:"optional" json:"items" yaml:"items"`
}

