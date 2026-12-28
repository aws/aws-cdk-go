package previewawscodebuildevents


// Type definition for Environment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const environment: codebuild_events.CodeBuildBuildPhaseChange.Environment = {
//     computeType: ['computeType'],
//     environmentVariables: [{
//       name: ['name'],
//       type: ['type'],
//       value: ['value'],
//     }],
//     image: ['image'],
//     imagePullCredentialsType: ['imagePullCredentialsType'],
//     privilegedMode: ['privilegedMode'],
//     type: ['type'],
//   };
//
// Experimental.
type CodeBuildBuildPhaseChange_Environment struct {
	// compute-type property.
	//
	// Specify an array of string values to match this event if the actual value of compute-type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ComputeType *[]*string `field:"optional" json:"computeType" yaml:"computeType"`
	// environment-variables property.
	//
	// Specify an array of string values to match this event if the actual value of environment-variables is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EnvironmentVariables *[]*CodeBuildBuildPhaseChange_EnvironmentItem `field:"optional" json:"environmentVariables" yaml:"environmentVariables"`
	// image property.
	//
	// Specify an array of string values to match this event if the actual value of image is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Image *[]*string `field:"optional" json:"image" yaml:"image"`
	// image-pull-credentials-type property.
	//
	// Specify an array of string values to match this event if the actual value of image-pull-credentials-type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ImagePullCredentialsType *[]*string `field:"optional" json:"imagePullCredentialsType" yaml:"imagePullCredentialsType"`
	// privileged-mode property.
	//
	// Specify an array of string values to match this event if the actual value of privileged-mode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PrivilegedMode *[]*string `field:"optional" json:"privilegedMode" yaml:"privilegedMode"`
	// type property.
	//
	// Specify an array of string values to match this event if the actual value of type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Type *[]*string `field:"optional" json:"type" yaml:"type"`
}

