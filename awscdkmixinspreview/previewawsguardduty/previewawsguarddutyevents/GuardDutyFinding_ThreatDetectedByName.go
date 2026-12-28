package previewawsguarddutyevents


// Type definition for ThreatDetectedByName.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const threatDetectedByName: guardduty_events.GuardDutyFinding.ThreatDetectedByName = {
//     itemCount: ['itemCount'],
//     shortened: ['shortened'],
//     threatNames: [{
//       filePaths: [{
//         fileName: ['fileName'],
//         filePath: ['filePath'],
//         hash: ['hash'],
//         volumeArn: ['volumeArn'],
//       }],
//       itemCount: ['itemCount'],
//       name: ['name'],
//       severity: ['severity'],
//     }],
//     uniqueThreatNameCount: ['uniqueThreatNameCount'],
//   };
//
// Experimental.
type GuardDutyFinding_ThreatDetectedByName struct {
	// itemCount property.
	//
	// Specify an array of string values to match this event if the actual value of itemCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ItemCount *[]*string `field:"optional" json:"itemCount" yaml:"itemCount"`
	// shortened property.
	//
	// Specify an array of string values to match this event if the actual value of shortened is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Shortened *[]*string `field:"optional" json:"shortened" yaml:"shortened"`
	// threatNames property.
	//
	// Specify an array of string values to match this event if the actual value of threatNames is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ThreatNames *[]*GuardDutyFinding_ThreatDetectedByNameItem `field:"optional" json:"threatNames" yaml:"threatNames"`
	// uniqueThreatNameCount property.
	//
	// Specify an array of string values to match this event if the actual value of uniqueThreatNameCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UniqueThreatNameCount *[]*string `field:"optional" json:"uniqueThreatNameCount" yaml:"uniqueThreatNameCount"`
}

