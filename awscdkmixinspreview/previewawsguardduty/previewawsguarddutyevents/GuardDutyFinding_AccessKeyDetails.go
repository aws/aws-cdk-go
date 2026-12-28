package previewawsguarddutyevents


// Type definition for AccessKeyDetails.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const accessKeyDetails: guardduty_events.GuardDutyFinding.AccessKeyDetails = {
//     accessKeyId: ['accessKeyId'],
//     principalId: ['principalId'],
//     userName: ['userName'],
//     userType: ['userType'],
//   };
//
// Experimental.
type GuardDutyFinding_AccessKeyDetails struct {
	// accessKeyId property.
	//
	// Specify an array of string values to match this event if the actual value of accessKeyId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AccessKeyId *[]*string `field:"optional" json:"accessKeyId" yaml:"accessKeyId"`
	// principalId property.
	//
	// Specify an array of string values to match this event if the actual value of principalId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PrincipalId *[]*string `field:"optional" json:"principalId" yaml:"principalId"`
	// userName property.
	//
	// Specify an array of string values to match this event if the actual value of userName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserName *[]*string `field:"optional" json:"userName" yaml:"userName"`
	// userType property.
	//
	// Specify an array of string values to match this event if the actual value of userType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserType *[]*string `field:"optional" json:"userType" yaml:"userType"`
}

