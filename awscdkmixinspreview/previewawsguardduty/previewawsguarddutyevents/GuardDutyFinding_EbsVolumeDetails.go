package previewawsguarddutyevents


// Type definition for EbsVolumeDetails.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const ebsVolumeDetails: guardduty_events.GuardDutyFinding.EbsVolumeDetails = {
//     scannedVolumeDetails: [{
//       deviceName: ['deviceName'],
//       encryptionType: ['encryptionType'],
//       kmsKeyArn: ['kmsKeyArn'],
//       snapshotArn: ['snapshotArn'],
//       volumeArn: ['volumeArn'],
//       volumeSizeInGb: ['volumeSizeInGb'],
//       volumeType: ['volumeType'],
//     }],
//     skippedVolumeDetails: ['skippedVolumeDetails'],
//   };
//
// Experimental.
type GuardDutyFinding_EbsVolumeDetails struct {
	// scannedVolumeDetails property.
	//
	// Specify an array of string values to match this event if the actual value of scannedVolumeDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScannedVolumeDetails *[]*GuardDutyFinding_EbsVolumeDetailsItem `field:"optional" json:"scannedVolumeDetails" yaml:"scannedVolumeDetails"`
	// skippedVolumeDetails property.
	//
	// Specify an array of string values to match this event if the actual value of skippedVolumeDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SkippedVolumeDetails *[]*string `field:"optional" json:"skippedVolumeDetails" yaml:"skippedVolumeDetails"`
}

