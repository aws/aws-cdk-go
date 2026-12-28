package previewawscodepipelineevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.codepipeline@CodePipelineActionExecutionStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codepipeline_events } from '@aws-cdk/mixins-preview/aws-codepipeline';
//   const codePipelineActionExecutionStateChangeProps: codepipeline_events.CodePipelineActionExecutionStateChange.CodePipelineActionExecutionStateChangeProps = {
//     action: ['action'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     executionId: ['executionId'],
//     executionResult: {
//       externalExecutionId: ['externalExecutionId'],
//       externalExecutionSummary: ['externalExecutionSummary'],
//       externalExecutionUrl: ['externalExecutionUrl'],
//     },
//     inputArtifacts: {
//       name: ['name'],
//       s3Location: {
//         bucket: ['bucket'],
//         key: ['key'],
//       },
//     },
//     outputArtifacts: {
//       name: ['name'],
//       s3Location: {
//         bucket: ['bucket'],
//         key: ['key'],
//       },
//     },
//     pipeline: ['pipeline'],
//     region: ['region'],
//     stage: ['stage'],
//     state: ['state'],
//     type: {
//       category: ['category'],
//       owner: ['owner'],
//       provider: ['provider'],
//       version: ['version'],
//     },
//     version: ['version'],
//   };
//
// Experimental.
type CodePipelineActionExecutionStateChange_CodePipelineActionExecutionStateChangeProps struct {
	// action property.
	//
	// Specify an array of string values to match this event if the actual value of action is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Action *[]*string `field:"optional" json:"action" yaml:"action"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// execution-id property.
	//
	// Specify an array of string values to match this event if the actual value of execution-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ExecutionId *[]*string `field:"optional" json:"executionId" yaml:"executionId"`
	// execution-result property.
	//
	// Specify an array of string values to match this event if the actual value of execution-result is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ExecutionResult *CodePipelineActionExecutionStateChange_ExecutionResult `field:"optional" json:"executionResult" yaml:"executionResult"`
	// input-artifacts property.
	//
	// Specify an array of string values to match this event if the actual value of input-artifacts is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InputArtifacts *CodePipelineActionExecutionStateChange_InputArtifacts `field:"optional" json:"inputArtifacts" yaml:"inputArtifacts"`
	// output-artifacts property.
	//
	// Specify an array of string values to match this event if the actual value of output-artifacts is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OutputArtifacts *CodePipelineActionExecutionStateChange_OutputArtifacts `field:"optional" json:"outputArtifacts" yaml:"outputArtifacts"`
	// pipeline property.
	//
	// Specify an array of string values to match this event if the actual value of pipeline is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Pipeline *[]*string `field:"optional" json:"pipeline" yaml:"pipeline"`
	// region property.
	//
	// Specify an array of string values to match this event if the actual value of region is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Region *[]*string `field:"optional" json:"region" yaml:"region"`
	// stage property.
	//
	// Specify an array of string values to match this event if the actual value of stage is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Stage *[]*string `field:"optional" json:"stage" yaml:"stage"`
	// state property.
	//
	// Specify an array of string values to match this event if the actual value of state is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	State *[]*string `field:"optional" json:"state" yaml:"state"`
	// type property.
	//
	// Specify an array of string values to match this event if the actual value of type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Type *CodePipelineActionExecutionStateChange_Type `field:"optional" json:"type" yaml:"type"`
	// version property.
	//
	// Specify an array of string values to match this event if the actual value of version is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Version *[]*string `field:"optional" json:"version" yaml:"version"`
}

