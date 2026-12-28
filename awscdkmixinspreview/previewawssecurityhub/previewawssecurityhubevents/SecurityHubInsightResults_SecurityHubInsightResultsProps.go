package previewawssecurityhubevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.securityhub@SecurityHubInsightResults event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as securityhub_events } from '@aws-cdk/mixins-preview/aws-securityhub';
//   const securityHubInsightResultsProps: securityhub_events.SecurityHubInsightResults.SecurityHubInsightResultsProps = {
//     actionDescription: ['actionDescription'],
//     actionName: ['actionName'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     insightArn: ['insightArn'],
//     insightName: ['insightName'],
//     insightResults: [{
//       insightResultsKey: 'insightResults',
//     }],
//     resultType: ['resultType'],
//   };
//
// Experimental.
type SecurityHubInsightResults_SecurityHubInsightResultsProps struct {
	// actionDescription property.
	//
	// Specify an array of string values to match this event if the actual value of actionDescription is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ActionDescription *[]*string `field:"optional" json:"actionDescription" yaml:"actionDescription"`
	// actionName property.
	//
	// Specify an array of string values to match this event if the actual value of actionName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ActionName *[]*string `field:"optional" json:"actionName" yaml:"actionName"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// insightArn property.
	//
	// Specify an array of string values to match this event if the actual value of insightArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InsightArn *[]*string `field:"optional" json:"insightArn" yaml:"insightArn"`
	// insightName property.
	//
	// Specify an array of string values to match this event if the actual value of insightName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InsightName *[]*string `field:"optional" json:"insightName" yaml:"insightName"`
	// insightResults property.
	//
	// Specify an array of string values to match this event if the actual value of insightResults is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InsightResults *[]*map[string]*string `field:"optional" json:"insightResults" yaml:"insightResults"`
	// resultType property.
	//
	// Specify an array of string values to match this event if the actual value of resultType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResultType *[]*string `field:"optional" json:"resultType" yaml:"resultType"`
}

