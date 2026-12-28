package previewawsguarddutyevents


// Type definition for LocalIpDetails_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const localIpDetails1: guardduty_events.GuardDutyFinding.LocalIpDetails1 = {
//     ipAddressV4: ['ipAddressV4'],
//   };
//
// Experimental.
type GuardDutyFinding_LocalIpDetails1 struct {
	// ipAddressV4 property.
	//
	// Specify an array of string values to match this event if the actual value of ipAddressV4 is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	IpAddressV4 *[]*string `field:"optional" json:"ipAddressV4" yaml:"ipAddressV4"`
}

