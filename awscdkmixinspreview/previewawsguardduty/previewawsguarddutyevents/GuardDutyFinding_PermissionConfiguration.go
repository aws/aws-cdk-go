package previewawsguarddutyevents


// Type definition for PermissionConfiguration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const permissionConfiguration: guardduty_events.GuardDutyFinding.PermissionConfiguration = {
//     accountLevelPermissions: {
//       blockPublicAccess: {
//         blockPublicAcls: ['blockPublicAcls'],
//         blockPublicPolicy: ['blockPublicPolicy'],
//         ignorePublicAcls: ['ignorePublicAcls'],
//         restrictPublicBuckets: ['restrictPublicBuckets'],
//       },
//     },
//     bucketLevelPermissions: {
//       accessControlList: {
//         allowsPublicReadAccess: ['allowsPublicReadAccess'],
//         allowsPublicWriteAccess: ['allowsPublicWriteAccess'],
//       },
//       blockPublicAccess: {
//         blockPublicAcls: ['blockPublicAcls'],
//         blockPublicPolicy: ['blockPublicPolicy'],
//         ignorePublicAcls: ['ignorePublicAcls'],
//         restrictPublicBuckets: ['restrictPublicBuckets'],
//       },
//       bucketPolicy: {
//         allowsPublicReadAccess: ['allowsPublicReadAccess'],
//         allowsPublicWriteAccess: ['allowsPublicWriteAccess'],
//       },
//     },
//   };
//
// Experimental.
type GuardDutyFinding_PermissionConfiguration struct {
	// accountLevelPermissions property.
	//
	// Specify an array of string values to match this event if the actual value of accountLevelPermissions is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AccountLevelPermissions *GuardDutyFinding_AccountLevelPermissions `field:"optional" json:"accountLevelPermissions" yaml:"accountLevelPermissions"`
	// bucketLevelPermissions property.
	//
	// Specify an array of string values to match this event if the actual value of bucketLevelPermissions is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BucketLevelPermissions *GuardDutyFinding_BucketLevelPermissions `field:"optional" json:"bucketLevelPermissions" yaml:"bucketLevelPermissions"`
}

