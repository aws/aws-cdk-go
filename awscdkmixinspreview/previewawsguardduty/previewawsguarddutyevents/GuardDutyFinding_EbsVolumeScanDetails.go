package previewawsguarddutyevents


// Type definition for EbsVolumeScanDetails.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const ebsVolumeScanDetails: guardduty_events.GuardDutyFinding.EbsVolumeScanDetails = {
//     scanCompletedAt: ['scanCompletedAt'],
//     scanDetections: {
//       highestSeverityThreatDetails: {
//         count: ['count'],
//         severity: ['severity'],
//         threatName: ['threatName'],
//       },
//       scannedItemCount: {
//         files: ['files'],
//         totalGb: ['totalGb'],
//         volumes: ['volumes'],
//       },
//       threatDetectedByName: {
//         itemCount: ['itemCount'],
//         shortened: ['shortened'],
//         threatNames: [{
//           filePaths: [{
//             fileName: ['fileName'],
//             filePath: ['filePath'],
//             hash: ['hash'],
//             volumeArn: ['volumeArn'],
//           }],
//           itemCount: ['itemCount'],
//           name: ['name'],
//           severity: ['severity'],
//         }],
//         uniqueThreatNameCount: ['uniqueThreatNameCount'],
//       },
//       threatsDetectedItemCount: {
//         files: ['files'],
//       },
//     },
//     scanId: ['scanId'],
//     scanStartedAt: ['scanStartedAt'],
//     sources: ['sources'],
//     triggerFindingId: ['triggerFindingId'],
//   };
//
// Experimental.
type GuardDutyFinding_EbsVolumeScanDetails struct {
	// scanCompletedAt property.
	//
	// Specify an array of string values to match this event if the actual value of scanCompletedAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScanCompletedAt *[]*string `field:"optional" json:"scanCompletedAt" yaml:"scanCompletedAt"`
	// scanDetections property.
	//
	// Specify an array of string values to match this event if the actual value of scanDetections is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScanDetections *GuardDutyFinding_ScanDetections `field:"optional" json:"scanDetections" yaml:"scanDetections"`
	// scanId property.
	//
	// Specify an array of string values to match this event if the actual value of scanId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScanId *[]*string `field:"optional" json:"scanId" yaml:"scanId"`
	// scanStartedAt property.
	//
	// Specify an array of string values to match this event if the actual value of scanStartedAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScanStartedAt *[]*string `field:"optional" json:"scanStartedAt" yaml:"scanStartedAt"`
	// sources property.
	//
	// Specify an array of string values to match this event if the actual value of sources is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Sources *[]*string `field:"optional" json:"sources" yaml:"sources"`
	// triggerFindingId property.
	//
	// Specify an array of string values to match this event if the actual value of triggerFindingId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TriggerFindingId *[]*string `field:"optional" json:"triggerFindingId" yaml:"triggerFindingId"`
}

