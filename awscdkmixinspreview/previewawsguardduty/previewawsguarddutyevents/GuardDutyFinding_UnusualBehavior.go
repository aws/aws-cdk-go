package previewawsguarddutyevents


// Type definition for UnusualBehavior.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as guardduty_events } from '@aws-cdk/mixins-preview/aws-guardduty';
//   const unusualBehavior: guardduty_events.GuardDutyFinding.UnusualBehavior = {
//     isUnusualUserIdentity: ['isUnusualUserIdentity'],
//     numberOfPast24HoursApIsBucketProfiling: ['numberOfPast24HoursApIsBucketProfiling'],
//     numberOfPast24HoursApIsBucketUserIdentityProfiling: ['numberOfPast24HoursApIsBucketUserIdentityProfiling'],
//     numberOfPast24HoursApIsUserIdentityProfiling: ['numberOfPast24HoursApIsUserIdentityProfiling'],
//     unusualApIsAccountProfiling: ['unusualApIsAccountProfiling'],
//     unusualApIsUserIdentityProfiling: ['unusualApIsUserIdentityProfiling'],
//     unusualAsNsAccountProfiling: ['unusualAsNsAccountProfiling'],
//     unusualAsNsBucketProfiling: ['unusualAsNsBucketProfiling'],
//     unusualAsNsUserIdentityProfiling: ['unusualAsNsUserIdentityProfiling'],
//     unusualBucketsAccountProfiling: ['unusualBucketsAccountProfiling'],
//     unusualBucketsUserIdentityProfiling: ['unusualBucketsUserIdentityProfiling'],
//     unusualUserAgentsAccountProfiling: ['unusualUserAgentsAccountProfiling'],
//     unusualUserAgentsUserIdentityProfiling: ['unusualUserAgentsUserIdentityProfiling'],
//     unusualUserNamesAccountProfiling: ['unusualUserNamesAccountProfiling'],
//     unusualUserNamesBucketProfiling: ['unusualUserNamesBucketProfiling'],
//     unusualUserTypesAccountProfiling: ['unusualUserTypesAccountProfiling'],
//   };
//
// Experimental.
type GuardDutyFinding_UnusualBehavior struct {
	// isUnusualUserIdentity property.
	//
	// Specify an array of string values to match this event if the actual value of isUnusualUserIdentity is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	IsUnusualUserIdentity *[]*string `field:"optional" json:"isUnusualUserIdentity" yaml:"isUnusualUserIdentity"`
	// numberOfPast24HoursAPIsBucketProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of numberOfPast24HoursAPIsBucketProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NumberOfPast24HoursApIsBucketProfiling *[]*string `field:"optional" json:"numberOfPast24HoursApIsBucketProfiling" yaml:"numberOfPast24HoursApIsBucketProfiling"`
	// numberOfPast24HoursAPIsBucketUserIdentityProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of numberOfPast24HoursAPIsBucketUserIdentityProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NumberOfPast24HoursApIsBucketUserIdentityProfiling *[]*string `field:"optional" json:"numberOfPast24HoursApIsBucketUserIdentityProfiling" yaml:"numberOfPast24HoursApIsBucketUserIdentityProfiling"`
	// numberOfPast24HoursAPIsUserIdentityProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of numberOfPast24HoursAPIsUserIdentityProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NumberOfPast24HoursApIsUserIdentityProfiling *[]*string `field:"optional" json:"numberOfPast24HoursApIsUserIdentityProfiling" yaml:"numberOfPast24HoursApIsUserIdentityProfiling"`
	// unusualAPIsAccountProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualAPIsAccountProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualApIsAccountProfiling *[]*string `field:"optional" json:"unusualApIsAccountProfiling" yaml:"unusualApIsAccountProfiling"`
	// unusualAPIsUserIdentityProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualAPIsUserIdentityProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualApIsUserIdentityProfiling *[]*string `field:"optional" json:"unusualApIsUserIdentityProfiling" yaml:"unusualApIsUserIdentityProfiling"`
	// unusualASNsAccountProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualASNsAccountProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualAsNsAccountProfiling *[]*string `field:"optional" json:"unusualAsNsAccountProfiling" yaml:"unusualAsNsAccountProfiling"`
	// unusualASNsBucketProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualASNsBucketProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualAsNsBucketProfiling *[]*string `field:"optional" json:"unusualAsNsBucketProfiling" yaml:"unusualAsNsBucketProfiling"`
	// unusualASNsUserIdentityProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualASNsUserIdentityProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualAsNsUserIdentityProfiling *[]*string `field:"optional" json:"unusualAsNsUserIdentityProfiling" yaml:"unusualAsNsUserIdentityProfiling"`
	// unusualBucketsAccountProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualBucketsAccountProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualBucketsAccountProfiling *[]*string `field:"optional" json:"unusualBucketsAccountProfiling" yaml:"unusualBucketsAccountProfiling"`
	// unusualBucketsUserIdentityProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualBucketsUserIdentityProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualBucketsUserIdentityProfiling *[]*string `field:"optional" json:"unusualBucketsUserIdentityProfiling" yaml:"unusualBucketsUserIdentityProfiling"`
	// unusualUserAgentsAccountProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualUserAgentsAccountProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualUserAgentsAccountProfiling *[]*string `field:"optional" json:"unusualUserAgentsAccountProfiling" yaml:"unusualUserAgentsAccountProfiling"`
	// unusualUserAgentsUserIdentityProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualUserAgentsUserIdentityProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualUserAgentsUserIdentityProfiling *[]*string `field:"optional" json:"unusualUserAgentsUserIdentityProfiling" yaml:"unusualUserAgentsUserIdentityProfiling"`
	// unusualUserNamesAccountProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualUserNamesAccountProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualUserNamesAccountProfiling *[]*string `field:"optional" json:"unusualUserNamesAccountProfiling" yaml:"unusualUserNamesAccountProfiling"`
	// unusualUserNamesBucketProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualUserNamesBucketProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualUserNamesBucketProfiling *[]*string `field:"optional" json:"unusualUserNamesBucketProfiling" yaml:"unusualUserNamesBucketProfiling"`
	// unusualUserTypesAccountProfiling property.
	//
	// Specify an array of string values to match this event if the actual value of unusualUserTypesAccountProfiling is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UnusualUserTypesAccountProfiling *[]*string `field:"optional" json:"unusualUserTypesAccountProfiling" yaml:"unusualUserTypesAccountProfiling"`
}

