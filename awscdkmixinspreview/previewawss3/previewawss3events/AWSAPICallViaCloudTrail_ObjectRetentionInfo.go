package previewawss3events


// Type definition for ObjectRetentionInfo.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as s3_events } from '@aws-cdk/mixins-preview/aws-s3';
//   const objectRetentionInfo: s3_events.AWSAPICallViaCloudTrail.ObjectRetentionInfo = {
//     legalHoldInfo: {
//       isUnderLegalHold: ['isUnderLegalHold'],
//       lastModifiedTime: ['lastModifiedTime'],
//     },
//     retentionInfo: {
//       lastModifiedTime: ['lastModifiedTime'],
//       retainUntilMode: ['retainUntilMode'],
//       retainUntilTime: ['retainUntilTime'],
//     },
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_ObjectRetentionInfo struct {
	// legalHoldInfo property.
	//
	// Specify an array of string values to match this event if the actual value of legalHoldInfo is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LegalHoldInfo *AWSAPICallViaCloudTrail_LegalHoldInfo `field:"optional" json:"legalHoldInfo" yaml:"legalHoldInfo"`
	// retentionInfo property.
	//
	// Specify an array of string values to match this event if the actual value of retentionInfo is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RetentionInfo *AWSAPICallViaCloudTrail_RetentionInfo `field:"optional" json:"retentionInfo" yaml:"retentionInfo"`
}

