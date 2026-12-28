package previewawscodepipelineevents


// Type definition for OutputArtifacts.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codepipeline_events } from '@aws-cdk/mixins-preview/aws-codepipeline';
//   const outputArtifacts: codepipeline_events.CodePipelineActionExecutionStateChange.OutputArtifacts = {
//     name: ['name'],
//     s3Location: {
//       bucket: ['bucket'],
//       key: ['key'],
//     },
//   };
//
// Experimental.
type CodePipelineActionExecutionStateChange_OutputArtifacts struct {
	// name property.
	//
	// Specify an array of string values to match this event if the actual value of name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Name *[]*string `field:"optional" json:"name" yaml:"name"`
	// s3location property.
	//
	// Specify an array of string values to match this event if the actual value of s3location is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	S3Location *CodePipelineActionExecutionStateChange_S3Location `field:"optional" json:"s3Location" yaml:"s3Location"`
}

