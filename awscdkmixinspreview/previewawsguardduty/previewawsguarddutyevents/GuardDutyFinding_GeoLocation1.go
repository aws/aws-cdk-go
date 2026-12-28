package previewawsguarddutyevents


// Type definition for GeoLocation_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const geoLocation1: guardduty_events.GuardDutyFinding.GeoLocation1 = {
//     lat: ['lat'],
//     lon: ['lon'],
//   };
//
// Experimental.
type GuardDutyFinding_GeoLocation1 struct {
	// lat property.
	//
	// Specify an array of string values to match this event if the actual value of lat is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Lat *[]*string `field:"optional" json:"lat" yaml:"lat"`
	// lon property.
	//
	// Specify an array of string values to match this event if the actual value of lon is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Lon *[]*string `field:"optional" json:"lon" yaml:"lon"`
}

