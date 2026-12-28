package previewawscodebuildevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.codebuild@CodeBuildBuildPhaseChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const codeBuildBuildPhaseChangeProps: codebuild_events.CodeBuildBuildPhaseChange.CodeBuildBuildPhaseChangeProps = {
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
//     completedPhase: ['completedPhase'],
//     completedPhaseContext: ['completedPhaseContext'],
//     completedPhaseDurationSeconds: ['completedPhaseDurationSeconds'],
//     completedPhaseEnd: ['completedPhaseEnd'],
//     completedPhaseStart: ['completedPhaseStart'],
//     completedPhaseStatus: ['completedPhaseStatus'],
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
type CodeBuildBuildPhaseChange_CodeBuildBuildPhaseChangeProps struct {
	// additional-information property.
	//
	// Specify an array of string values to match this event if the actual value of additional-information is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AdditionalInformation *CodeBuildBuildPhaseChange_AdditionalInformation `field:"optional" json:"additionalInformation" yaml:"additionalInformation"`
	// build-id property.
	//
	// Specify an array of string values to match this event if the actual value of build-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BuildId *[]*string `field:"optional" json:"buildId" yaml:"buildId"`
	// completed-phase property.
	//
	// Specify an array of string values to match this event if the actual value of completed-phase is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CompletedPhase *[]*string `field:"optional" json:"completedPhase" yaml:"completedPhase"`
	// completed-phase-context property.
	//
	// Specify an array of string values to match this event if the actual value of completed-phase-context is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CompletedPhaseContext *[]*string `field:"optional" json:"completedPhaseContext" yaml:"completedPhaseContext"`
	// completed-phase-duration-seconds property.
	//
	// Specify an array of string values to match this event if the actual value of completed-phase-duration-seconds is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CompletedPhaseDurationSeconds *[]*string `field:"optional" json:"completedPhaseDurationSeconds" yaml:"completedPhaseDurationSeconds"`
	// completed-phase-end property.
	//
	// Specify an array of string values to match this event if the actual value of completed-phase-end is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CompletedPhaseEnd *[]*string `field:"optional" json:"completedPhaseEnd" yaml:"completedPhaseEnd"`
	// completed-phase-start property.
	//
	// Specify an array of string values to match this event if the actual value of completed-phase-start is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CompletedPhaseStart *[]*string `field:"optional" json:"completedPhaseStart" yaml:"completedPhaseStart"`
	// completed-phase-status property.
	//
	// Specify an array of string values to match this event if the actual value of completed-phase-status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CompletedPhaseStatus *[]*string `field:"optional" json:"completedPhaseStatus" yaml:"completedPhaseStatus"`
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

