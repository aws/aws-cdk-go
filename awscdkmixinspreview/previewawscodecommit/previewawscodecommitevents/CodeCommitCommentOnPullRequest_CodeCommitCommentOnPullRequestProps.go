package previewawscodecommitevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.codecommit@CodeCommitCommentOnPullRequest event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codecommit_events } from '@aws-cdk/mixins-preview/aws-codecommit';
//   const codeCommitCommentOnPullRequestProps: codecommit_events.CodeCommitCommentOnPullRequest.CodeCommitCommentOnPullRequestProps = {
//     afterCommitId: ['afterCommitId'],
//     beforeCommitId: ['beforeCommitId'],
//     callerUserArn: ['callerUserArn'],
//     commentId: ['commentId'],
//     event: ['event'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     inReplyTo: ['inReplyTo'],
//     notificationBody: ['notificationBody'],
//     pullRequestId: ['pullRequestId'],
//     repositoryId: ['repositoryId'],
//     repositoryName: ['repositoryName'],
//   };
//
// Experimental.
type CodeCommitCommentOnPullRequest_CodeCommitCommentOnPullRequestProps struct {
	// afterCommitId property.
	//
	// Specify an array of string values to match this event if the actual value of afterCommitId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AfterCommitId *[]*string `field:"optional" json:"afterCommitId" yaml:"afterCommitId"`
	// beforeCommitId property.
	//
	// Specify an array of string values to match this event if the actual value of beforeCommitId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BeforeCommitId *[]*string `field:"optional" json:"beforeCommitId" yaml:"beforeCommitId"`
	// callerUserArn property.
	//
	// Specify an array of string values to match this event if the actual value of callerUserArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CallerUserArn *[]*string `field:"optional" json:"callerUserArn" yaml:"callerUserArn"`
	// commentId property.
	//
	// Specify an array of string values to match this event if the actual value of commentId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CommentId *[]*string `field:"optional" json:"commentId" yaml:"commentId"`
	// event property.
	//
	// Specify an array of string values to match this event if the actual value of event is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Event *[]*string `field:"optional" json:"event" yaml:"event"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// inReplyTo property.
	//
	// Specify an array of string values to match this event if the actual value of inReplyTo is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InReplyTo *[]*string `field:"optional" json:"inReplyTo" yaml:"inReplyTo"`
	// notificationBody property.
	//
	// Specify an array of string values to match this event if the actual value of notificationBody is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NotificationBody *[]*string `field:"optional" json:"notificationBody" yaml:"notificationBody"`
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
	// Default: - Filter with the Repository reference.
	//
	// Experimental.
	RepositoryId *[]*string `field:"optional" json:"repositoryId" yaml:"repositoryId"`
	// repositoryName property.
	//
	// Specify an array of string values to match this event if the actual value of repositoryName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RepositoryName *[]*string `field:"optional" json:"repositoryName" yaml:"repositoryName"`
}

