package previewawsguarddutyevents


// Type definition for PublicAccess.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const publicAccess: guardduty_events.GuardDutyFinding.PublicAccess = {
//     effectivePermission: ['effectivePermission'],
//     permissionConfiguration: {
//       accountLevelPermissions: {
//         blockPublicAccess: {
//           blockPublicAcls: ['blockPublicAcls'],
//           blockPublicPolicy: ['blockPublicPolicy'],
//           ignorePublicAcls: ['ignorePublicAcls'],
//           restrictPublicBuckets: ['restrictPublicBuckets'],
//         },
//       },
//       bucketLevelPermissions: {
//         accessControlList: {
//           allowsPublicReadAccess: ['allowsPublicReadAccess'],
//           allowsPublicWriteAccess: ['allowsPublicWriteAccess'],
//         },
//         blockPublicAccess: {
//           blockPublicAcls: ['blockPublicAcls'],
//           blockPublicPolicy: ['blockPublicPolicy'],
//           ignorePublicAcls: ['ignorePublicAcls'],
//           restrictPublicBuckets: ['restrictPublicBuckets'],
//         },
//         bucketPolicy: {
//           allowsPublicReadAccess: ['allowsPublicReadAccess'],
//           allowsPublicWriteAccess: ['allowsPublicWriteAccess'],
//         },
//       },
//     },
//   };
//
// Experimental.
type GuardDutyFinding_PublicAccess struct {
	// effectivePermission property.
	//
	// Specify an array of string values to match this event if the actual value of effectivePermission is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EffectivePermission *[]*string `field:"optional" json:"effectivePermission" yaml:"effectivePermission"`
	// permissionConfiguration property.
	//
	// Specify an array of string values to match this event if the actual value of permissionConfiguration is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PermissionConfiguration *GuardDutyFinding_PermissionConfiguration `field:"optional" json:"permissionConfiguration" yaml:"permissionConfiguration"`
}

