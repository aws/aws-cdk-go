package previewawsguarddutyevents


// Type definition for Country_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const country1: guardduty_events.GuardDutyFinding.Country1 = {
//     countryName: ['countryName'],
//   };
//
// Experimental.
type GuardDutyFinding_Country1 struct {
	// countryName property.
	//
	// Specify an array of string values to match this event if the actual value of countryName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CountryName *[]*string `field:"optional" json:"countryName" yaml:"countryName"`
}

