package previewawsdlmevents


// Type definition for PolicyDetails.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as dlm_events } from '@aws-cdk/mixins-preview/aws-dlm';
//   const policyDetails: dlm_events.AWSAPICallViaCloudTrail.PolicyDetails = {
//     policyType: ['policyType'],
//     resourceTypes: ['resourceTypes'],
//     schedules: [{
//       copyTags: ['copyTags'],
//       createRule: {
//         interval: ['interval'],
//         intervalUnit: ['intervalUnit'],
//         times: ['times'],
//       },
//       fastRestoreRule: {
//         availabilityZones: ['availabilityZones'],
//         count: ['count'],
//       },
//       name: ['name'],
//       retainRule: {
//         count: ['count'],
//       },
//       tagsToAdd: [{
//         key: ['key'],
//         value: ['value'],
//       }],
//     }],
//     targetTags: [{
//       key: ['key'],
//       value: ['value'],
//     }],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_PolicyDetails struct {
	// PolicyType property.
	//
	// Specify an array of string values to match this event if the actual value of PolicyType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PolicyType *[]*string `field:"optional" json:"policyType" yaml:"policyType"`
	// ResourceTypes property.
	//
	// Specify an array of string values to match this event if the actual value of ResourceTypes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResourceTypes *[]*string `field:"optional" json:"resourceTypes" yaml:"resourceTypes"`
	// Schedules property.
	//
	// Specify an array of string values to match this event if the actual value of Schedules is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Schedules *[]*AWSAPICallViaCloudTrail_PolicyDetailsItem `field:"optional" json:"schedules" yaml:"schedules"`
	// TargetTags property.
	//
	// Specify an array of string values to match this event if the actual value of TargetTags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TargetTags *[]*AWSAPICallViaCloudTrail_PolicyDetailsItem1 `field:"optional" json:"targetTags" yaml:"targetTags"`
}

