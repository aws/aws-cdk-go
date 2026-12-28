package previewawscodepipelineevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.codepipeline@CodePipelinePipelineExecutionStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codepipeline_events } from '@aws-cdk/mixins-preview/aws-codepipeline';
//   const codePipelinePipelineExecutionStateChangeProps: codepipeline_events.CodePipelinePipelineExecutionStateChange.CodePipelinePipelineExecutionStateChangeProps = {
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     executionId: ['executionId'],
//     executionTrigger: {
//       triggerDetail: ['triggerDetail'],
//       triggerType: ['triggerType'],
//     },
//     pipeline: ['pipeline'],
//     state: ['state'],
//     version: ['version'],
//   };
//
// Experimental.
type CodePipelinePipelineExecutionStateChange_CodePipelinePipelineExecutionStateChangeProps struct {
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
	// execution-trigger property.
	//
	// Specify an array of string values to match this event if the actual value of execution-trigger is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ExecutionTrigger *CodePipelinePipelineExecutionStateChange_ExecutionTrigger `field:"optional" json:"executionTrigger" yaml:"executionTrigger"`
	// pipeline property.
	//
	// Specify an array of string values to match this event if the actual value of pipeline is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Pipeline *[]*string `field:"optional" json:"pipeline" yaml:"pipeline"`
	// state property.
	//
	// Specify an array of string values to match this event if the actual value of state is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	State *[]*string `field:"optional" json:"state" yaml:"state"`
	// version property.
	//
	// Specify an array of string values to match this event if the actual value of version is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Version *[]*string `field:"optional" json:"version" yaml:"version"`
}

