package previewawsec2events


// Type definition for GroupSet_1Item.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const groupSet1Item: ec2_events.AWSAPICallViaCloudTrail.GroupSet1Item = {
//     groupId: ['groupId'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_GroupSet1Item struct {
	// groupId property.
	//
	// Specify an array of string values to match this event if the actual value of groupId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GroupId *[]*string `field:"optional" json:"groupId" yaml:"groupId"`
}

