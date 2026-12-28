package previewawsguarddutyevents


// Type definition for EcsClusterDetails.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const ecsClusterDetails: guardduty_events.GuardDutyFinding.EcsClusterDetails = {
//     arn: ['arn'],
//     name: ['name'],
//     status: ['status'],
//     tags: [{
//       key: ['key'],
//       value: ['value'],
//     }],
//     taskDetails: {
//       arn: ['arn'],
//       containers: [{
//         image: ['image'],
//         name: ['name'],
//       }],
//       createdAt: ['createdAt'],
//       definitionArn: ['definitionArn'],
//       startedAt: ['startedAt'],
//       startedBy: ['startedBy'],
//       version: ['version'],
//     },
//   };
//
// Experimental.
type GuardDutyFinding_EcsClusterDetails struct {
	// arn property.
	//
	// Specify an array of string values to match this event if the actual value of arn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Arn *[]*string `field:"optional" json:"arn" yaml:"arn"`
	// name property.
	//
	// Specify an array of string values to match this event if the actual value of name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Name *[]*string `field:"optional" json:"name" yaml:"name"`
	// status property.
	//
	// Specify an array of string values to match this event if the actual value of status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Status *[]*string `field:"optional" json:"status" yaml:"status"`
	// tags property.
	//
	// Specify an array of string values to match this event if the actual value of tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *[]*GuardDutyFinding_EcsClusterDetailsItem `field:"optional" json:"tags" yaml:"tags"`
	// taskDetails property.
	//
	// Specify an array of string values to match this event if the actual value of taskDetails is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TaskDetails *GuardDutyFinding_TaskDetails `field:"optional" json:"taskDetails" yaml:"taskDetails"`
}

