package previewawsguarddutyevents


// Type definition for BucketLevelPermissions.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const bucketLevelPermissions: guardduty_events.GuardDutyFinding.BucketLevelPermissions = {
//     accessControlList: {
//       allowsPublicReadAccess: ['allowsPublicReadAccess'],
//       allowsPublicWriteAccess: ['allowsPublicWriteAccess'],
//     },
//     blockPublicAccess: {
//       blockPublicAcls: ['blockPublicAcls'],
//       blockPublicPolicy: ['blockPublicPolicy'],
//       ignorePublicAcls: ['ignorePublicAcls'],
//       restrictPublicBuckets: ['restrictPublicBuckets'],
//     },
//     bucketPolicy: {
//       allowsPublicReadAccess: ['allowsPublicReadAccess'],
//       allowsPublicWriteAccess: ['allowsPublicWriteAccess'],
//     },
//   };
//
// Experimental.
type GuardDutyFinding_BucketLevelPermissions struct {
	// accessControlList property.
	//
	// Specify an array of string values to match this event if the actual value of accessControlList is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AccessControlList *GuardDutyFinding_AccessControlList `field:"optional" json:"accessControlList" yaml:"accessControlList"`
	// blockPublicAccess property.
	//
	// Specify an array of string values to match this event if the actual value of blockPublicAccess is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BlockPublicAccess *GuardDutyFinding_BlockPublicAccess `field:"optional" json:"blockPublicAccess" yaml:"blockPublicAccess"`
	// bucketPolicy property.
	//
	// Specify an array of string values to match this event if the actual value of bucketPolicy is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BucketPolicy *GuardDutyFinding_AccessControlList `field:"optional" json:"bucketPolicy" yaml:"bucketPolicy"`
}

