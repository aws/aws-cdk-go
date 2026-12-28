package previewawsguarddutyevents


// Type definition for ThreatDetectedByNameItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const threatDetectedByNameItem: guardduty_events.GuardDutyFinding.ThreatDetectedByNameItem = {
//     filePaths: [{
//       fileName: ['fileName'],
//       filePath: ['filePath'],
//       hash: ['hash'],
//       volumeArn: ['volumeArn'],
//     }],
//     itemCount: ['itemCount'],
//     name: ['name'],
//     severity: ['severity'],
//   };
//
// Experimental.
type GuardDutyFinding_ThreatDetectedByNameItem struct {
	// filePaths property.
	//
	// Specify an array of string values to match this event if the actual value of filePaths is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FilePaths *[]*GuardDutyFinding_ThreatDetectedByNameItemItem `field:"optional" json:"filePaths" yaml:"filePaths"`
	// itemCount property.
	//
	// Specify an array of string values to match this event if the actual value of itemCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ItemCount *[]*string `field:"optional" json:"itemCount" yaml:"itemCount"`
	// name property.
	//
	// Specify an array of string values to match this event if the actual value of name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Name *[]*string `field:"optional" json:"name" yaml:"name"`
	// severity property.
	//
	// Specify an array of string values to match this event if the actual value of severity is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Severity *[]*string `field:"optional" json:"severity" yaml:"severity"`
}

