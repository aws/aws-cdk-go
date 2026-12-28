package previewawsguarddutyevents


// Type definition for AccountLevelPermissions.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const accountLevelPermissions: guardduty_events.GuardDutyFinding.AccountLevelPermissions = {
//     blockPublicAccess: {
//       blockPublicAcls: ['blockPublicAcls'],
//       blockPublicPolicy: ['blockPublicPolicy'],
//       ignorePublicAcls: ['ignorePublicAcls'],
//       restrictPublicBuckets: ['restrictPublicBuckets'],
//     },
//   };
//
// Experimental.
type GuardDutyFinding_AccountLevelPermissions struct {
	// blockPublicAccess property.
	//
	// Specify an array of string values to match this event if the actual value of blockPublicAccess is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BlockPublicAccess *GuardDutyFinding_BlockPublicAccess `field:"optional" json:"blockPublicAccess" yaml:"blockPublicAccess"`
}

