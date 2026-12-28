package previewawscodecommitevents


// Type definition for ResponseElements.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codecommit_events } from '@aws-cdk/mixins-preview/aws-codecommit';
//
//   declare const approvalRules: any;
//   const responseElements: codecommit_events.AWSAPICallViaCloudTrail.ResponseElements = {
//     afterBlobId: ['afterBlobId'],
//     afterCommitId: ['afterCommitId'],
//     beforeBlobId: ['beforeBlobId'],
//     beforeCommitId: ['beforeCommitId'],
//     blobId: ['blobId'],
//     comment: {
//       authorArn: ['authorArn'],
//       clientRequestToken: ['clientRequestToken'],
//       commentId: ['commentId'],
//       content: ['content'],
//       creationDate: ['creationDate'],
//       deleted: ['deleted'],
//       inReplyTo: ['inReplyTo'],
//       lastModifiedDate: ['lastModifiedDate'],
//     },
//     commitId: ['commitId'],
//     deletedBranch: {
//       branchName: ['branchName'],
//       commitId: ['commitId'],
//     },
//     filePath: ['filePath'],
//     filesAdded: [{
//       absolutePath: ['absolutePath'],
//       blobId: ['blobId'],
//       fileMode: ['fileMode'],
//     }],
//     filesDeleted: [{
//       absolutePath: ['absolutePath'],
//       blobId: ['blobId'],
//       fileMode: ['fileMode'],
//     }],
//     filesUpdated: [{
//       absolutePath: ['absolutePath'],
//       blobId: ['blobId'],
//       fileMode: ['fileMode'],
//     }],
//     location: {
//       filePath: ['filePath'],
//       filePosition: ['filePosition'],
//       relativeFileVersion: ['relativeFileVersion'],
//     },
//     pullRequest: {
//       approvalRules: [approvalRules],
//       authorArn: ['authorArn'],
//       clientRequestToken: ['clientRequestToken'],
//       creationDate: ['creationDate'],
//       description: ['description'],
//       lastActivityDate: ['lastActivityDate'],
//       pullRequestId: ['pullRequestId'],
//       pullRequestStatus: ['pullRequestStatus'],
//       pullRequestTargets: [{
//         destinationCommit: ['destinationCommit'],
//         destinationReference: ['destinationReference'],
//         mergeBase: ['mergeBase'],
//         mergeMetadata: {
//           isMerged: ['isMerged'],
//           mergeCommitId: ['mergeCommitId'],
//           mergedBy: ['mergedBy'],
//           mergeOption: ['mergeOption'],
//         },
//         repositoryName: ['repositoryName'],
//         sourceCommit: ['sourceCommit'],
//         sourceReference: ['sourceReference'],
//       }],
//       revisionId: ['revisionId'],
//       title: ['title'],
//     },
//     pullRequestId: ['pullRequestId'],
//     repositoryId: ['repositoryId'],
//     repositoryMetadata: {
//       accountId: ['accountId'],
//       arn: ['arn'],
//       cloneUrlHttp: ['cloneUrlHttp'],
//       cloneUrlSsh: ['cloneUrlSsh'],
//       creationDate: ['creationDate'],
//       lastModifiedDate: ['lastModifiedDate'],
//       repositoryDescription: ['repositoryDescription'],
//       repositoryId: ['repositoryId'],
//       repositoryName: ['repositoryName'],
//     },
//     repositoryName: ['repositoryName'],
//     treeId: ['treeId'],
//     uploadId: ['uploadId'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_ResponseElements struct {
	// afterBlobId property.
	//
	// Specify an array of string values to match this event if the actual value of afterBlobId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AfterBlobId *[]*string `field:"optional" json:"afterBlobId" yaml:"afterBlobId"`
	// afterCommitId property.
	//
	// Specify an array of string values to match this event if the actual value of afterCommitId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AfterCommitId *[]*string `field:"optional" json:"afterCommitId" yaml:"afterCommitId"`
	// beforeBlobId property.
	//
	// Specify an array of string values to match this event if the actual value of beforeBlobId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BeforeBlobId *[]*string `field:"optional" json:"beforeBlobId" yaml:"beforeBlobId"`
	// beforeCommitId property.
	//
	// Specify an array of string values to match this event if the actual value of beforeCommitId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BeforeCommitId *[]*string `field:"optional" json:"beforeCommitId" yaml:"beforeCommitId"`
	// blobId property.
	//
	// Specify an array of string values to match this event if the actual value of blobId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BlobId *[]*string `field:"optional" json:"blobId" yaml:"blobId"`
	// comment property.
	//
	// Specify an array of string values to match this event if the actual value of comment is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Comment *AWSAPICallViaCloudTrail_Comment `field:"optional" json:"comment" yaml:"comment"`
	// commitId property.
	//
	// Specify an array of string values to match this event if the actual value of commitId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CommitId *[]*string `field:"optional" json:"commitId" yaml:"commitId"`
	// deletedBranch property.
	//
	// Specify an array of string values to match this event if the actual value of deletedBranch is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DeletedBranch *AWSAPICallViaCloudTrail_DeletedBranch `field:"optional" json:"deletedBranch" yaml:"deletedBranch"`
	// filePath property.
	//
	// Specify an array of string values to match this event if the actual value of filePath is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FilePath *[]*string `field:"optional" json:"filePath" yaml:"filePath"`
	// filesAdded property.
	//
	// Specify an array of string values to match this event if the actual value of filesAdded is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FilesAdded *[]*AWSAPICallViaCloudTrail_ResponseElementsItem `field:"optional" json:"filesAdded" yaml:"filesAdded"`
	// filesDeleted property.
	//
	// Specify an array of string values to match this event if the actual value of filesDeleted is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FilesDeleted *[]*AWSAPICallViaCloudTrail_ResponseElementsItem `field:"optional" json:"filesDeleted" yaml:"filesDeleted"`
	// filesUpdated property.
	//
	// Specify an array of string values to match this event if the actual value of filesUpdated is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FilesUpdated *[]*AWSAPICallViaCloudTrail_ResponseElementsItem `field:"optional" json:"filesUpdated" yaml:"filesUpdated"`
	// location property.
	//
	// Specify an array of string values to match this event if the actual value of location is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Location *AWSAPICallViaCloudTrail_Location `field:"optional" json:"location" yaml:"location"`
	// pullRequest property.
	//
	// Specify an array of string values to match this event if the actual value of pullRequest is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PullRequest *AWSAPICallViaCloudTrail_PullRequest `field:"optional" json:"pullRequest" yaml:"pullRequest"`
	// pullRequestId property.
	//
	// Specify an array of string values to match this event if the actual value of pullRequestId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PullRequestId *[]*string `field:"optional" json:"pullRequestId" yaml:"pullRequestId"`
	// repositoryId property.
	//
	// Specify an array of string values to match this event if the actual value of repositoryId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RepositoryId *[]*string `field:"optional" json:"repositoryId" yaml:"repositoryId"`
	// repositoryMetadata property.
	//
	// Specify an array of string values to match this event if the actual value of repositoryMetadata is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RepositoryMetadata *AWSAPICallViaCloudTrail_RepositoryMetadata `field:"optional" json:"repositoryMetadata" yaml:"repositoryMetadata"`
	// repositoryName property.
	//
	// Specify an array of string values to match this event if the actual value of repositoryName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RepositoryName *[]*string `field:"optional" json:"repositoryName" yaml:"repositoryName"`
	// treeId property.
	//
	// Specify an array of string values to match this event if the actual value of treeId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TreeId *[]*string `field:"optional" json:"treeId" yaml:"treeId"`
	// uploadId property.
	//
	// Specify an array of string values to match this event if the actual value of uploadId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UploadId *[]*string `field:"optional" json:"uploadId" yaml:"uploadId"`
}

