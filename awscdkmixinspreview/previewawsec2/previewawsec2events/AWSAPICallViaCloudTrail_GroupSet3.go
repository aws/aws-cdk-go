package previewawsec2events


// Type definition for GroupSet_3.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const groupSet3: ec2_events.AWSAPICallViaCloudTrail.GroupSet3 = {
//     items: [{
//       groupId: ['groupId'],
//       groupName: ['groupName'],
//     }],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_GroupSet3 struct {
	// items property.
	//
	// Specify an array of string values to match this event if the actual value of items is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Items *[]*AWSAPICallViaCloudTrail_GroupSet2Item `field:"optional" json:"items" yaml:"items"`
}

