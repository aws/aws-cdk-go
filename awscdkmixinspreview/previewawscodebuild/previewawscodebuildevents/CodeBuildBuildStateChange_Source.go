package previewawscodebuildevents


// Type definition for Source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const source: codebuild_events.CodeBuildBuildStateChange.Source = {
//     auth: {
//       resource: ['resource'],
//       type: ['type'],
//     },
//     buildspec: ['buildspec'],
//     location: ['location'],
//     type: ['type'],
//   };
//
// Experimental.
type CodeBuildBuildStateChange_Source struct {
	// auth property.
	//
	// Specify an array of string values to match this event if the actual value of auth is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Auth *CodeBuildBuildStateChange_Auth `field:"optional" json:"auth" yaml:"auth"`
	// buildspec property.
	//
	// Specify an array of string values to match this event if the actual value of buildspec is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Buildspec *[]*string `field:"optional" json:"buildspec" yaml:"buildspec"`
	// location property.
	//
	// Specify an array of string values to match this event if the actual value of location is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Location *[]*string `field:"optional" json:"location" yaml:"location"`
	// type property.
	//
	// Specify an array of string values to match this event if the actual value of type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Type *[]*string `field:"optional" json:"type" yaml:"type"`
}

