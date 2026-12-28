package previewawsec2events


// Type definition for TagSpecificationSet.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const tagSpecificationSet: ec2_events.AWSAPICallViaCloudTrail.TagSpecificationSet = {
//     items: [{
//       resourceType: ['resourceType'],
//       tags: [{
//         key: ['key'],
//         value: ['value'],
//       }],
//     }],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_TagSpecificationSet struct {
	// items property.
	//
	// Specify an array of string values to match this event if the actual value of items is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Items *[]*AWSAPICallViaCloudTrail_TagSpecificationSetItem `field:"optional" json:"items" yaml:"items"`
}

