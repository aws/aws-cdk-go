package previewawscodebuildevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.codebuild@CodeBuildBuildStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const codeBuildBuildStateChangeProps: codebuild_events.CodeBuildBuildStateChange.CodeBuildBuildStateChangeProps = {
//     additionalInformation: {
//       artifact: {
//         location: ['location'],
//         md5Sum: ['md5Sum'],
//         sha256Sum: ['sha256Sum'],
//       },
//       buildComplete: ['buildComplete'],
//       buildStartTime: ['buildStartTime'],
//       cache: {
//         location: ['location'],
//         type: ['type'],
//       },
//       environment: {
//         computeType: ['computeType'],
//         environmentVariables: [{
//           name: ['name'],
//           type: ['type'],
//           value: ['value'],
//         }],
//         image: ['image'],
//         imagePullCredentialsType: ['imagePullCredentialsType'],
//         privilegedMode: ['privilegedMode'],
//         type: ['type'],
//       },
//       initiator: ['initiator'],
//       logs: {
//         deepLink: ['deepLink'],
//         groupName: ['groupName'],
//         streamName: ['streamName'],
//       },
//       networkInterface: {
//         eniId: ['eniId'],
//         subnetId: ['subnetId'],
//       },
//       phases: [{
//         durationInSeconds: ['durationInSeconds'],
//         endTime: ['endTime'],
//         phaseContext: ['phaseContext'],
//         phaseStatus: ['phaseStatus'],
//         phaseType: ['phaseType'],
//         startTime: ['startTime'],
//       }],
//       queuedTimeoutInMinutes: ['queuedTimeoutInMinutes'],
//       source: {
//         auth: {
//           resource: ['resource'],
//           type: ['type'],
//         },
//         buildspec: ['buildspec'],
//         location: ['location'],
//         type: ['type'],
//       },
//       sourceVersion: ['sourceVersion'],
//       timeoutInMinutes: ['timeoutInMinutes'],
//       vpcConfig: {
//         securityGroupIds: ['securityGroupIds'],
//         subnets: [{
//           buildFleetAz: ['buildFleetAz'],
//           customerAz: ['customerAz'],
//           subnetId: ['subnetId'],
//         }],
//         vpcId: ['vpcId'],
//       },
//     },
//     buildId: ['buildId'],
//     buildStatus: ['buildStatus'],
//     currentPhase: ['currentPhase'],
//     currentPhaseContext: ['currentPhaseContext'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     projectName: ['projectName'],
//     version: ['version'],
//   };
//
// Experimental.
type CodeBuildBuildStateChange_CodeBuildBuildStateChangeProps struct {
	// additional-information property.
	//
	// Specify an array of string values to match this event if the actual value of additional-information is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AdditionalInformation *CodeBuildBuildStateChange_AdditionalInformation `field:"optional" json:"additionalInformation" yaml:"additionalInformation"`
	// build-id property.
	//
	// Specify an array of string values to match this event if the actual value of build-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BuildId *[]*string `field:"optional" json:"buildId" yaml:"buildId"`
	// build-status property.
	//
	// Specify an array of string values to match this event if the actual value of build-status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BuildStatus *[]*string `field:"optional" json:"buildStatus" yaml:"buildStatus"`
	// current-phase property.
	//
	// Specify an array of string values to match this event if the actual value of current-phase is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CurrentPhase *[]*string `field:"optional" json:"currentPhase" yaml:"currentPhase"`
	// current-phase-context property.
	//
	// Specify an array of string values to match this event if the actual value of current-phase-context is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CurrentPhaseContext *[]*string `field:"optional" json:"currentPhaseContext" yaml:"currentPhaseContext"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// project-name property.
	//
	// Specify an array of string values to match this event if the actual value of project-name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Project reference.
	//
	// Experimental.
	ProjectName *[]*string `field:"optional" json:"projectName" yaml:"projectName"`
	// version property.
	//
	// Specify an array of string values to match this event if the actual value of version is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Version *[]*string `field:"optional" json:"version" yaml:"version"`
}

