package previewawscodecommitevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.codecommit@AWSAPICallViaCloudTrail event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codecommit_events } from '@aws-cdk/mixins-preview/aws-codecommit';
//
//   declare const approvalRules: any;
//   const aWSAPICallViaCloudTrailProps: codecommit_events.AWSAPICallViaCloudTrail.AWSAPICallViaCloudTrailProps = {
//     additionalEventData: {
//       capabilities: ['capabilities'],
//       clone: ['clone'],
//       dataTransferred: ['dataTransferred'],
//       protocol: ['protocol'],
//       repositoryId: ['repositoryId'],
//       repositoryName: ['repositoryName'],
//       shallow: ['shallow'],
//     },
//     apiVersion: ['apiVersion'],
//     awsRegion: ['awsRegion'],
//     errorCode: ['errorCode'],
//     errorMessage: ['errorMessage'],
//     eventId: ['eventId'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     eventName: ['eventName'],
//     eventSource: ['eventSource'],
//     eventTime: ['eventTime'],
//     eventType: ['eventType'],
//     eventVersion: ['eventVersion'],
//     readOnly: ['readOnly'],
//     requestId: ['requestId'],
//     requestParameters: {
//       afterCommitId: ['afterCommitId'],
//       approvalRuleTemplateContent: ['approvalRuleTemplateContent'],
//       approvalRuleTemplateDescription: ['approvalRuleTemplateDescription'],
//       approvalRuleTemplateName: ['approvalRuleTemplateName'],
//       approvalState: ['approvalState'],
//       archiveType: ['archiveType'],
//       beforeCommitId: ['beforeCommitId'],
//       branchName: ['branchName'],
//       clientRequestToken: ['clientRequestToken'],
//       commentId: ['commentId'],
//       commitId: ['commitId'],
//       commitIds: ['commitIds'],
//       commitMessage: ['commitMessage'],
//       conflictDetailLevel: ['conflictDetailLevel'],
//       conflictResolutionStrategy: ['conflictResolutionStrategy'],
//       content: ['content'],
//       defaultBranchName: ['defaultBranchName'],
//       deleteFiles: [{
//         filePath: ['filePath'],
//       }],
//       description: ['description'],
//       destinationCommitSpecifier: ['destinationCommitSpecifier'],
//       fileMode: ['fileMode'],
//       filePath: ['filePath'],
//       filePaths: ['filePaths'],
//       inReplyTo: ['inReplyTo'],
//       keepEmptyFolders: ['keepEmptyFolders'],
//       location: {
//         filePath: ['filePath'],
//         filePosition: ['filePosition'],
//         relativeFileVersion: ['relativeFileVersion'],
//       },
//       maxConflictFiles: ['maxConflictFiles'],
//       maxMergeHunks: ['maxMergeHunks'],
//       mergeOption: ['mergeOption'],
//       name: ['name'],
//       newName: ['newName'],
//       oldName: ['oldName'],
//       parentCommitId: ['parentCommitId'],
//       pullRequestId: ['pullRequestId'],
//       pullRequestIds: ['pullRequestIds'],
//       pullRequestStatus: ['pullRequestStatus'],
//       putFiles: [{
//         filePath: ['filePath'],
//       }],
//       references: [{
//         commit: ['commit'],
//         ref: ['ref'],
//       }],
//       repositoryDescription: ['repositoryDescription'],
//       repositoryName: ['repositoryName'],
//       resourceArn: ['resourceArn'],
//       revisionId: ['revisionId'],
//       s3Bucket: ['s3Bucket'],
//       s3Key: ['s3Key'],
//       sourceCommitSpecifier: ['sourceCommitSpecifier'],
//       tagKeys: ['tagKeys'],
//       tags: {
//         tagsKey: 'tags',
//       },
//       targetBranch: ['targetBranch'],
//       targets: [{
//         destinationReference: ['destinationReference'],
//         repositoryName: ['repositoryName'],
//         sourceReference: ['sourceReference'],
//       }],
//       throwIfClosed: ['throwIfClosed'],
//       title: ['title'],
//       uploadId: ['uploadId'],
//     },
//     resources: [{
//       accountId: ['accountId'],
//       arn: ['arn'],
//       type: ['type'],
//     }],
//     responseElements: {
//       afterBlobId: ['afterBlobId'],
//       afterCommitId: ['afterCommitId'],
//       beforeBlobId: ['beforeBlobId'],
//       beforeCommitId: ['beforeCommitId'],
//       blobId: ['blobId'],
//       comment: {
//         authorArn: ['authorArn'],
//         clientRequestToken: ['clientRequestToken'],
//         commentId: ['commentId'],
//         content: ['content'],
//         creationDate: ['creationDate'],
//         deleted: ['deleted'],
//         inReplyTo: ['inReplyTo'],
//         lastModifiedDate: ['lastModifiedDate'],
//       },
//       commitId: ['commitId'],
//       deletedBranch: {
//         branchName: ['branchName'],
//         commitId: ['commitId'],
//       },
//       filePath: ['filePath'],
//       filesAdded: [{
//         absolutePath: ['absolutePath'],
//         blobId: ['blobId'],
//         fileMode: ['fileMode'],
//       }],
//       filesDeleted: [{
//         absolutePath: ['absolutePath'],
//         blobId: ['blobId'],
//         fileMode: ['fileMode'],
//       }],
//       filesUpdated: [{
//         absolutePath: ['absolutePath'],
//         blobId: ['blobId'],
//         fileMode: ['fileMode'],
//       }],
//       location: {
//         filePath: ['filePath'],
//         filePosition: ['filePosition'],
//         relativeFileVersion: ['relativeFileVersion'],
//       },
//       pullRequest: {
//         approvalRules: [approvalRules],
//         authorArn: ['authorArn'],
//         clientRequestToken: ['clientRequestToken'],
//         creationDate: ['creationDate'],
//         description: ['description'],
//         lastActivityDate: ['lastActivityDate'],
//         pullRequestId: ['pullRequestId'],
//         pullRequestStatus: ['pullRequestStatus'],
//         pullRequestTargets: [{
//           destinationCommit: ['destinationCommit'],
//           destinationReference: ['destinationReference'],
//           mergeBase: ['mergeBase'],
//           mergeMetadata: {
//             isMerged: ['isMerged'],
//             mergeCommitId: ['mergeCommitId'],
//             mergedBy: ['mergedBy'],
//             mergeOption: ['mergeOption'],
//           },
//           repositoryName: ['repositoryName'],
//           sourceCommit: ['sourceCommit'],
//           sourceReference: ['sourceReference'],
//         }],
//         revisionId: ['revisionId'],
//         title: ['title'],
//       },
//       pullRequestId: ['pullRequestId'],
//       repositoryId: ['repositoryId'],
//       repositoryMetadata: {
//         accountId: ['accountId'],
//         arn: ['arn'],
//         cloneUrlHttp: ['cloneUrlHttp'],
//         cloneUrlSsh: ['cloneUrlSsh'],
//         creationDate: ['creationDate'],
//         lastModifiedDate: ['lastModifiedDate'],
//         repositoryDescription: ['repositoryDescription'],
//         repositoryId: ['repositoryId'],
//         repositoryName: ['repositoryName'],
//       },
//       repositoryName: ['repositoryName'],
//       treeId: ['treeId'],
//       uploadId: ['uploadId'],
//     },
//     sourceIpAddress: ['sourceIpAddress'],
//     userAgent: ['userAgent'],
//     userIdentity: {
//       accessKeyId: ['accessKeyId'],
//       accountId: ['accountId'],
//       arn: ['arn'],
//       principalId: ['principalId'],
//       sessionContext: {
//         attributes: {
//           creationDate: ['creationDate'],
//           mfaAuthenticated: ['mfaAuthenticated'],
//         },
//         sessionIssuer: {
//           accountId: ['accountId'],
//           arn: ['arn'],
//           principalId: ['principalId'],
//           type: ['type'],
//           userName: ['userName'],
//         },
//         webIdFederationData: ['webIdFederationData'],
//       },
//       type: ['type'],
//       userName: ['userName'],
//     },
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_AWSAPICallViaCloudTrailProps struct {
	// additionalEventData property.
	//
	// Specify an array of string values to match this event if the actual value of additionalEventData is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AdditionalEventData *AWSAPICallViaCloudTrail_AdditionalEventData `field:"optional" json:"additionalEventData" yaml:"additionalEventData"`
	// apiVersion property.
	//
	// Specify an array of string values to match this event if the actual value of apiVersion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ApiVersion *[]*string `field:"optional" json:"apiVersion" yaml:"apiVersion"`
	// awsRegion property.
	//
	// Specify an array of string values to match this event if the actual value of awsRegion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AwsRegion *[]*string `field:"optional" json:"awsRegion" yaml:"awsRegion"`
	// errorCode property.
	//
	// Specify an array of string values to match this event if the actual value of errorCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorCode *[]*string `field:"optional" json:"errorCode" yaml:"errorCode"`
	// errorMessage property.
	//
	// Specify an array of string values to match this event if the actual value of errorMessage is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorMessage *[]*string `field:"optional" json:"errorMessage" yaml:"errorMessage"`
	// eventID property.
	//
	// Specify an array of string values to match this event if the actual value of eventID is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventId *[]*string `field:"optional" json:"eventId" yaml:"eventId"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// eventName property.
	//
	// Specify an array of string values to match this event if the actual value of eventName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventName *[]*string `field:"optional" json:"eventName" yaml:"eventName"`
	// eventSource property.
	//
	// Specify an array of string values to match this event if the actual value of eventSource is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventSource *[]*string `field:"optional" json:"eventSource" yaml:"eventSource"`
	// eventTime property.
	//
	// Specify an array of string values to match this event if the actual value of eventTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventTime *[]*string `field:"optional" json:"eventTime" yaml:"eventTime"`
	// eventType property.
	//
	// Specify an array of string values to match this event if the actual value of eventType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventType *[]*string `field:"optional" json:"eventType" yaml:"eventType"`
	// eventVersion property.
	//
	// Specify an array of string values to match this event if the actual value of eventVersion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventVersion *[]*string `field:"optional" json:"eventVersion" yaml:"eventVersion"`
	// readOnly property.
	//
	// Specify an array of string values to match this event if the actual value of readOnly is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ReadOnly *[]*string `field:"optional" json:"readOnly" yaml:"readOnly"`
	// requestID property.
	//
	// Specify an array of string values to match this event if the actual value of requestID is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestId *[]*string `field:"optional" json:"requestId" yaml:"requestId"`
	// requestParameters property.
	//
	// Specify an array of string values to match this event if the actual value of requestParameters is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestParameters *AWSAPICallViaCloudTrail_RequestParameters `field:"optional" json:"requestParameters" yaml:"requestParameters"`
	// resources property.
	//
	// Specify an array of string values to match this event if the actual value of resources is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Resources *[]*AWSAPICallViaCloudTrail_AwsapiCallViaCloudTrailItem `field:"optional" json:"resources" yaml:"resources"`
	// responseElements property.
	//
	// Specify an array of string values to match this event if the actual value of responseElements is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResponseElements *AWSAPICallViaCloudTrail_ResponseElements `field:"optional" json:"responseElements" yaml:"responseElements"`
	// sourceIPAddress property.
	//
	// Specify an array of string values to match this event if the actual value of sourceIPAddress is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceIpAddress *[]*string `field:"optional" json:"sourceIpAddress" yaml:"sourceIpAddress"`
	// userAgent property.
	//
	// Specify an array of string values to match this event if the actual value of userAgent is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserAgent *[]*string `field:"optional" json:"userAgent" yaml:"userAgent"`
	// userIdentity property.
	//
	// Specify an array of string values to match this event if the actual value of userIdentity is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserIdentity *AWSAPICallViaCloudTrail_UserIdentity `field:"optional" json:"userIdentity" yaml:"userIdentity"`
}

