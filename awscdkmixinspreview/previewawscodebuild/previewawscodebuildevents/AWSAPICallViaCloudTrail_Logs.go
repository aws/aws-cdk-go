package previewawscodebuildevents


// Type definition for Logs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const logs: codebuild_events.AWSAPICallViaCloudTrail.Logs = {
//     deepLink: ['deepLink'],
//     groupName: ['groupName'],
//     streamName: ['streamName'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_Logs struct {
	// deepLink property.
	//
	// Specify an array of string values to match this event if the actual value of deepLink is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DeepLink *[]*string `field:"optional" json:"deepLink" yaml:"deepLink"`
	// groupName property.
	//
	// Specify an array of string values to match this event if the actual value of groupName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GroupName *[]*string `field:"optional" json:"groupName" yaml:"groupName"`
	// streamName property.
	//
	// Specify an array of string values to match this event if the actual value of streamName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StreamName *[]*string `field:"optional" json:"streamName" yaml:"streamName"`
}

