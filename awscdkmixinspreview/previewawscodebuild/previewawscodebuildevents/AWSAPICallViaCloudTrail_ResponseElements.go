package previewawscodebuildevents


// Type definition for ResponseElements.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const responseElements: codebuild_events.AWSAPICallViaCloudTrail.ResponseElements = {
//     buildProperty: {
//       arn: ['arn'],
//       artifacts: {
//         encryptionDisabled: ['encryptionDisabled'],
//         location: ['location'],
//       },
//       buildComplete: ['buildComplete'],
//       buildStatus: ['buildStatus'],
//       cache: {
//         location: ['location'],
//         type: ['type'],
//       },
//       currentPhase: ['currentPhase'],
//       encryptionKey: ['encryptionKey'],
//       endTime: ['endTime'],
//       environment: {
//         certificate: ['certificate'],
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
//       id: ['id'],
//       initiator: ['initiator'],
//       logs: {
//         deepLink: ['deepLink'],
//         groupName: ['groupName'],
//         streamName: ['streamName'],
//       },
//       phases: [{
//         durationInSeconds: ['durationInSeconds'],
//         endTime: ['endTime'],
//         phaseContext: ['phaseContext'],
//         phaseStatus: ['phaseStatus'],
//         phaseType: ['phaseType'],
//         startTime: ['startTime'],
//       }],
//       projectName: ['projectName'],
//       queuedTimeoutInMinutes: ['queuedTimeoutInMinutes'],
//       resolvedSourceVersion: ['resolvedSourceVersion'],
//       serviceRole: ['serviceRole'],
//       source: {
//         auth: {
//           type: ['type'],
//         },
//         buildspec: ['buildspec'],
//         insecureSsl: ['insecureSsl'],
//         location: ['location'],
//         reportBuildStatus: ['reportBuildStatus'],
//         type: ['type'],
//       },
//       sourceVersion: ['sourceVersion'],
//       startTime: ['startTime'],
//       timeoutInMinutes: ['timeoutInMinutes'],
//       vpcConfig: {
//         securityGroupIds: ['securityGroupIds'],
//         subnets: ['subnets'],
//         vpcId: ['vpcId'],
//       },
//     },
//     message: ['message'],
//     project: {
//       arn: ['arn'],
//       artifacts: {
//         encryptionDisabled: ['encryptionDisabled'],
//         location: ['location'],
//         name: ['name'],
//         namespaceType: ['namespaceType'],
//         packaging: ['packaging'],
//         type: ['type'],
//       },
//       badge: {
//         badgeEnabled: ['badgeEnabled'],
//         badgeRequestUrl: ['badgeRequestUrl'],
//       },
//       cache: {
//         location: ['location'],
//         type: ['type'],
//       },
//       created: ['created'],
//       description: ['description'],
//       encryptionKey: ['encryptionKey'],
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
//       lastModified: ['lastModified'],
//       name: ['name'],
//       queuedTimeoutInMinutes: ['queuedTimeoutInMinutes'],
//       serviceRole: ['serviceRole'],
//       source: {
//         auth: {
//           type: ['type'],
//         },
//         buildspec: ['buildspec'],
//         gitCloneDepth: ['gitCloneDepth'],
//         gitSubmodulesConfig: {
//           fetchSubmodules: ['fetchSubmodules'],
//         },
//         insecureSsl: ['insecureSsl'],
//         location: ['location'],
//         reportBuildStatus: ['reportBuildStatus'],
//         type: ['type'],
//       },
//       sourceVersion: ['sourceVersion'],
//       tags: [{
//         key: ['key'],
//         value: ['value'],
//       }],
//       timeoutInMinutes: ['timeoutInMinutes'],
//     },
//     webhook: {
//       branchFilter: ['branchFilter'],
//       lastModifiedSecret: ['lastModifiedSecret'],
//       payloadUrl: ['payloadUrl'],
//       url: ['url'],
//     },
//     webhookDeletedStatus: ['webhookDeletedStatus'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_ResponseElements struct {
	// build property.
	//
	// Specify an array of string values to match this event if the actual value of build is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BuildProperty *AWSAPICallViaCloudTrail_Build `field:"optional" json:"buildProperty" yaml:"buildProperty"`
	// message property.
	//
	// Specify an array of string values to match this event if the actual value of message is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Message *[]*string `field:"optional" json:"message" yaml:"message"`
	// project property.
	//
	// Specify an array of string values to match this event if the actual value of project is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Project *AWSAPICallViaCloudTrail_Project `field:"optional" json:"project" yaml:"project"`
	// webhook property.
	//
	// Specify an array of string values to match this event if the actual value of webhook is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Webhook *AWSAPICallViaCloudTrail_Webhook `field:"optional" json:"webhook" yaml:"webhook"`
	// webhookDeletedStatus property.
	//
	// Specify an array of string values to match this event if the actual value of webhookDeletedStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	WebhookDeletedStatus *[]*string `field:"optional" json:"webhookDeletedStatus" yaml:"webhookDeletedStatus"`
}

