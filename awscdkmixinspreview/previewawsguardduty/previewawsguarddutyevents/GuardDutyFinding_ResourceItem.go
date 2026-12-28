package previewawsguarddutyevents


// Type definition for ResourceItem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const resourceItem: guardduty_events.GuardDutyFinding.ResourceItem = {
//     arn: ['arn'],
//     createdAt: ['createdAt'],
//     defaultServerSideEncryption: {
//       encryptionType: ['encryptionType'],
//       kmsMasterKeyArn: ['kmsMasterKeyArn'],
//     },
//     name: ['name'],
//     owner: {
//       id: ['id'],
//     },
//     publicAccess: {
//       effectivePermission: ['effectivePermission'],
//       permissionConfiguration: {
//         accountLevelPermissions: {
//           blockPublicAccess: {
//             blockPublicAcls: ['blockPublicAcls'],
//             blockPublicPolicy: ['blockPublicPolicy'],
//             ignorePublicAcls: ['ignorePublicAcls'],
//             restrictPublicBuckets: ['restrictPublicBuckets'],
//           },
//         },
//         bucketLevelPermissions: {
//           accessControlList: {
//             allowsPublicReadAccess: ['allowsPublicReadAccess'],
//             allowsPublicWriteAccess: ['allowsPublicWriteAccess'],
//           },
//           blockPublicAccess: {
//             blockPublicAcls: ['blockPublicAcls'],
//             blockPublicPolicy: ['blockPublicPolicy'],
//             ignorePublicAcls: ['ignorePublicAcls'],
//             restrictPublicBuckets: ['restrictPublicBuckets'],
//           },
//           bucketPolicy: {
//             allowsPublicReadAccess: ['allowsPublicReadAccess'],
//             allowsPublicWriteAccess: ['allowsPublicWriteAccess'],
//           },
//         },
//       },
//     },
//     tags: [{
//       key: ['key'],
//       value: ['value'],
//     }],
//     type: ['type'],
//   };
//
// Experimental.
type GuardDutyFinding_ResourceItem struct {
	// arn property.
	//
	// Specify an array of string values to match this event if the actual value of arn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Arn *[]*string `field:"optional" json:"arn" yaml:"arn"`
	// createdAt property.
	//
	// Specify an array of string values to match this event if the actual value of createdAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CreatedAt *[]*string `field:"optional" json:"createdAt" yaml:"createdAt"`
	// defaultServerSideEncryption property.
	//
	// Specify an array of string values to match this event if the actual value of defaultServerSideEncryption is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DefaultServerSideEncryption *GuardDutyFinding_DefaultServerSideEncryption `field:"optional" json:"defaultServerSideEncryption" yaml:"defaultServerSideEncryption"`
	// name property.
	//
	// Specify an array of string values to match this event if the actual value of name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Name *[]*string `field:"optional" json:"name" yaml:"name"`
	// owner property.
	//
	// Specify an array of string values to match this event if the actual value of owner is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Owner *GuardDutyFinding_Owner `field:"optional" json:"owner" yaml:"owner"`
	// publicAccess property.
	//
	// Specify an array of string values to match this event if the actual value of publicAccess is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PublicAccess *GuardDutyFinding_PublicAccess `field:"optional" json:"publicAccess" yaml:"publicAccess"`
	// tags property.
	//
	// Specify an array of string values to match this event if the actual value of tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *[]*GuardDutyFinding_EcsClusterDetailsItem `field:"optional" json:"tags" yaml:"tags"`
	// type property.
	//
	// Specify an array of string values to match this event if the actual value of type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Type *[]*string `field:"optional" json:"type" yaml:"type"`
}

