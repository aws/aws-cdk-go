package previewawsguarddutyevents


// Type definition for City_2.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const city2: guardduty_events.GuardDutyFinding.City2 = {
//     cityName: ['cityName'],
//   };
//
// Experimental.
type GuardDutyFinding_City2 struct {
	// cityName property.
	//
	// Specify an array of string values to match this event if the actual value of cityName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CityName *[]*string `field:"optional" json:"cityName" yaml:"cityName"`
}

