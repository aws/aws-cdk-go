package previewawsguarddutyevents


// Type definition for ScanDetections.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const scanDetections: guardduty_events.GuardDutyFinding.ScanDetections = {
//     highestSeverityThreatDetails: {
//       count: ['count'],
//       severity: ['severity'],
//       threatName: ['threatName'],
//     },
//     scannedItemCount: {
//       files: ['files'],
//       totalGb: ['totalGb'],
//       volumes: ['volumes'],
//     },
//     threatDetectedByName: {
//       itemCount: ['itemCount'],
//       shortened: ['shortened'],
//       threatNames: [{
//         filePaths: [{
//           fileName: ['fileName'],
//           filePath: ['filePath'],
//           hash: ['hash'],
//           volumeArn: ['volumeArn'],
//         }],
//         itemCount: ['itemCount'],
//         name: ['name'],
//         severity: ['severity'],
//       }],
//       uniqueThreatNameCount: ['uniqueThreatNameCount'],
//     },
//     threatsDetectedItemCount: {
//       files: ['files'],
//     },
//   };
//
// Experimental.
type GuardDutyFinding_ScanDetections struct {
	// highestSeverityThreatDetails property.
	//
	// Specify an array of string values to match this event if the actual value of highestSeverityThreatDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HighestSeverityThreatDetails *GuardDutyFinding_HighestSeverityThreatDetails `field:"optional" json:"highestSeverityThreatDetails" yaml:"highestSeverityThreatDetails"`
	// scannedItemCount property.
	//
	// Specify an array of string values to match this event if the actual value of scannedItemCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScannedItemCount *GuardDutyFinding_ScannedItemCount `field:"optional" json:"scannedItemCount" yaml:"scannedItemCount"`
	// threatDetectedByName property.
	//
	// Specify an array of string values to match this event if the actual value of threatDetectedByName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ThreatDetectedByName *GuardDutyFinding_ThreatDetectedByName `field:"optional" json:"threatDetectedByName" yaml:"threatDetectedByName"`
	// threatsDetectedItemCount property.
	//
	// Specify an array of string values to match this event if the actual value of threatsDetectedItemCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ThreatsDetectedItemCount *GuardDutyFinding_ThreatsDetectedItemCount `field:"optional" json:"threatsDetectedItemCount" yaml:"threatsDetectedItemCount"`
}

